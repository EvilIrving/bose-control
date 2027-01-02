package cain.com.bosecontrol;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.bluetooth.BluetoothAdapter;
import android.bluetooth.BluetoothDevice;
import android.bluetooth.BluetoothGatt;
import android.bluetooth.BluetoothGattCallback;
import android.bluetooth.BluetoothGattCharacteristic;
import android.bluetooth.BluetoothGattDescriptor;
import android.bluetooth.BluetoothGattService;
import android.bluetooth.BluetoothManager;
import android.bluetooth.BluetoothProfile;
import android.bluetooth.BluetoothSocket;
import android.bluetooth.le.BluetoothLeScanner;
import android.bluetooth.le.ScanCallback;
import android.bluetooth.le.ScanRecord;
import android.bluetooth.le.ScanResult;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelUuid;
import android.provider.Settings;
import android.view.View;

import java.io.InputStream;
import java.io.OutputStream;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * Native Android Dual-Stack Bluetooth bridge (Classic SPP 0x1101 + BLE FEBE GATT with MTU 517,
 * explicit CCCD 0x2902 write, runtime permission prompt, and BLE scanner fallback for dual-address headphones)
 * mounted as an invisible 0x0 NSGo native view (`core.Native{Component: "bose-bt"}`).
 */
@SuppressLint("MissingPermission")
public final class BoseBtView extends View {
    public interface OnBtEventListener {
        void onBtEvent(String payload);
    }

    private static final UUID SPP_UUID = UUID.fromString("00001101-0000-1000-8000-00805F9B34FB");
    private static final UUID FEBE_SVC_1 = UUID.fromString("0000FEBE-0000-0000-0000-000000000000");
    private static final UUID FEBE_SVC_2 = UUID.fromString("0000FEBE-0000-1000-8000-00805F9B34FB");
    private static final UUID CHAR_SECURE = UUID.fromString("C65B8F2F-AEE2-4C89-B758-BC4892D6F2D8");
    private static final UUID CHAR_PLAIN = UUID.fromString("D417C028-9818-4354-99D1-2AC09D074591");
    private static final UUID CCCD_UUID = UUID.fromString("00002902-0000-1000-8000-00805F9B34FB");
    private static final int REQ_BT_PERMS = 1082;

    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private final ExecutorService sppWriter = Executors.newSingleThreadExecutor();
    private final Map<String, String> knownDevices = new LinkedHashMap<>();
    private volatile OnBtEventListener listener;

    private volatile BluetoothSocket sppSocket;
    private volatile OutputStream sppOut;
    private volatile BluetoothGatt activeGatt;
    private volatile BluetoothGattCharacteristic activeChar;
    private volatile ScanCallback activeScanCb;

    public BoseBtView(Context context) {
        super(context);
    }

    public void setOnBtEventListener(OnBtEventListener l) {
        this.listener = l;
        if (l != null) {
            mainHandler.postDelayed(() -> refreshPeers(""), 60);
        }
    }

    private void emit(String msg) {
        mainHandler.post(() -> {
            OnBtEventListener l = this.listener;
            if (l != null) {
                l.onBtEvent(msg);
            }
        });
    }

    private Activity findActivity() {
        Context c = getContext();
        while (c instanceof ContextWrapper) {
            if (c instanceof Activity) {
                return (Activity) c;
            }
            c = ((ContextWrapper) c).getBaseContext();
        }
        return null;
    }

    private BluetoothAdapter adapter() {
        BluetoothManager bm = (BluetoothManager) getContext().getSystemService(Context.BLUETOOTH_SERVICE);
        return bm != null ? bm.getAdapter() : BluetoothAdapter.getDefaultAdapter();
    }

    private boolean hasConnectPerm() {
        if (Build.VERSION.SDK_INT >= 31) {
            return getContext().checkSelfPermission(Manifest.permission.BLUETOOTH_CONNECT) == PackageManager.PERMISSION_GRANTED;
        }
        return true;
    }

    private boolean hasScanPerm() {
        if (Build.VERSION.SDK_INT >= 31) {
            return getContext().checkSelfPermission(Manifest.permission.BLUETOOTH_SCAN) == PackageManager.PERMISSION_GRANTED;
        }
        return getContext().checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED;
    }

    private void requestBtPermissionsIfNeeded() {
        Activity act = findActivity();
        if (act == null) return;
        if (Build.VERSION.SDK_INT >= 31) {
            act.requestPermissions(new String[]{
                    Manifest.permission.BLUETOOTH_CONNECT,
                    Manifest.permission.BLUETOOTH_SCAN
            }, REQ_BT_PERMS);
        } else if (Build.VERSION.SDK_INT >= 23) {
            act.requestPermissions(new String[]{
                    Manifest.permission.ACCESS_FINE_LOCATION
            }, REQ_BT_PERMS);
        }
        // Re-check shortly after user responds to system permission dialog
        mainHandler.postDelayed(() -> {
            if (hasConnectPerm()) {
                refreshPeers("");
            }
        }, 2500);
    }

    public void refreshPeers(String unused) {
        BluetoothAdapter ad = adapter();
        if (ad == null || !ad.isEnabled()) {
            emit("ERR|off|Bluetooth disabled");
            return;
        }
        if (!hasConnectPerm()) {
            requestBtPermissionsIfNeeded();
            emit("ERR|denied|Bluetooth permission required");
            return;
        }
        synchronized (knownDevices) {
            Set<BluetoothDevice> bonded = ad.getBondedDevices();
            if (bonded != null) {
                for (BluetoothDevice d : bonded) {
                    String nm = d.getName() != null ? d.getName().replace("|", " ").replace(",", " ") : "";
                    String addr = d.getAddress() != null ? d.getAddress() : "";
                    if (!addr.isEmpty() && !nm.isEmpty()) {
                        knownDevices.put(addr, nm);
                    }
                }
            }
            BluetoothManager bm = (BluetoothManager) getContext().getSystemService(Context.BLUETOOTH_SERVICE);
            if (bm != null) {
                List<BluetoothDevice> gattConnected = bm.getConnectedDevices(BluetoothProfile.GATT);
                if (gattConnected != null) {
                    for (BluetoothDevice d : gattConnected) {
                        String nm = d.getName() != null ? d.getName().replace("|", " ").replace(",", " ") : "";
                        String addr = d.getAddress() != null ? d.getAddress() : "";
                        if (!addr.isEmpty() && !nm.isEmpty()) {
                            knownDevices.put(addr, nm);
                        }
                    }
                }
            }
        }
        emitKnownPeers();
        startBriefBleScan(ad, null);
    }

    private void emitKnownPeers() {
        StringBuilder sb = new StringBuilder("PEERS");
        synchronized (knownDevices) {
            for (Map.Entry<String, String> e : knownDevices.entrySet()) {
                sb.append("|").append(e.getKey()).append(",").append(e.getValue());
            }
        }
        emit(sb.toString());
    }

    private static boolean hasFebeRecord(ScanRecord rec) {
        if (rec == null) return false;
        if (rec.getManufacturerSpecificData(0x009E) != null) return true;
        List<ParcelUuid> uuids = rec.getServiceUuids();
        if (uuids != null) {
            for (ParcelUuid u : uuids) {
                String s = u.getUuid().toString().toUpperCase(Locale.ROOT);
                if (s.contains("0000FEBE")) return true;
            }
        }
        return false;
    }

    private static String normalizeName(String nm) {
        if (nm == null) return "";
        String t = nm.trim();
        if (t.regionMatches(true, 0, "LE-", 0, 3)) {
            t = t.substring(3).trim();
        }
        return t;
    }

    private void startBriefBleScan(BluetoothAdapter ad, final String autoConnectTargetName) {
        if (!hasScanPerm()) return;
        final BluetoothLeScanner scanner = ad.getBluetoothLeScanner();
        if (scanner == null) return;
        stopActiveScan(scanner);

        final AtomicBoolean connectedFromScan = new AtomicBoolean(false);
        final ScanCallback cb = new ScanCallback() {
            @Override
            public void onScanResult(int callbackType, ScanResult result) {
                if (result == null || result.getDevice() == null) return;
                BluetoothDevice d = result.getDevice();
                ScanRecord rec = result.getScanRecord();
                String nm = d.getName();
                if ((nm == null || nm.isEmpty()) && rec != null) {
                    nm = rec.getDeviceName();
                }
                boolean febe = hasFebeRecord(rec);
                if (!febe && (nm == null || !nm.toLowerCase(Locale.ROOT).contains("bose") && !nm.toLowerCase(Locale.ROOT).contains("qc"))) {
                    return;
                }
                String cleanNm = (nm != null && !nm.isEmpty()) ? nm.replace("|", " ").replace(",", " ") : "Bose Headphones";
                String addr = d.getAddress();
                boolean added = false;
                synchronized (knownDevices) {
                    if (addr != null && !addr.isEmpty() && !knownDevices.containsKey(addr)) {
                        knownDevices.put(addr, cleanNm);
                        added = true;
                    }
                }
                if (added && autoConnectTargetName == null) {
                    emitKnownPeers();
                }
                if (autoConnectTargetName != null && !connectedFromScan.get()) {
                    String want = normalizeName(autoConnectTargetName).toLowerCase(Locale.ROOT);
                    String got = normalizeName(cleanNm).toLowerCase(Locale.ROOT);
                    if (febe || (!want.isEmpty() && (got.equals(want) || got.contains(want) || want.contains(got)))) {
                        if (connectedFromScan.compareAndSet(false, true)) {
                            stopActiveScan(scanner);
                            openGattDirect(d, addr, cleanNm, false);
                        }
                    }
                }
            }
        };
        activeScanCb = cb;
        try {
            scanner.startScan(cb);
            mainHandler.postDelayed(() -> stopActiveScan(scanner), 4500);
        } catch (Throwable ignored) {
        }
    }

    private void stopActiveScan(BluetoothLeScanner scanner) {
        ScanCallback cb = activeScanCb;
        activeScanCb = null;
        if (cb != null && scanner != null) {
            try { scanner.stopScan(cb); } catch (Throwable ignored) {}
        }
    }

    public void connectAddress(String address) {
        disconnectNow("");
        BluetoothAdapter ad = adapter();
        if (ad == null || !hasConnectPerm() || address == null || address.isEmpty()) {
            emit("ERR|unavailable|Cannot open Bluetooth device");
            return;
        }
        BluetoothDevice dev;
        try {
            dev = ad.getRemoteDevice(address);
        } catch (Throwable t) {
            emit("ERR|invalid|" + t.getMessage());
            return;
        }
        String devName = dev.getName() != null ? dev.getName() : "Bose";
        new Thread(() -> {
            // 1. Try official Classic RFCOMM SPP (0x1101) first
            try {
                BluetoothSocket sock = dev.createRfcommSocketToServiceRecord(SPP_UUID);
                sock.connect();
                sppSocket = sock;
                sppOut = sock.getOutputStream();
                emit("OPEN|SPP|" + address + "|" + devName);
                InputStream in = sock.getInputStream();
                byte[] buf = new byte[259];
                int n;
                while ((n = in.read(buf)) > 0) {
                    emit("RX|" + toHex(buf, n));
                }
                emit("DISC|" + address);
                return;
            } catch (Throwable ignored) {
                closeSpp();
            }
            // 2. Fallback to BLE FEBE GATT (and scan RPA LE address if classic MAC does not host GATT)
            openGattDirect(dev, address, devName, true);
        }, "bose-bt-connect").start();
    }

    private void openGattDirect(BluetoothDevice dev, String address, String devName, boolean fallbackToLeScan) {
        mainHandler.post(() -> {
            final AtomicBoolean opened = new AtomicBoolean(false);
            activeGatt = dev.connectGatt(getContext(), false, new BluetoothGattCallback() {
                @Override
                public void onConnectionStateChange(BluetoothGatt gatt, int status, int newState) {
                    if (newState == BluetoothProfile.STATE_CONNECTED) {
                        gatt.requestMtu(517);
                    } else if (newState == BluetoothProfile.STATE_DISCONNECTED) {
                        closeBle();
                        if (!opened.get() && fallbackToLeScan) {
                            BluetoothAdapter ad = adapter();
                            if (ad != null) {
                                startBriefBleScan(ad, devName);
                            }
                        } else {
                            emit("DISC|" + address);
                        }
                    }
                }

                @Override
                public void onMtuChanged(BluetoothGatt gatt, int mtu, int status) {
                    gatt.discoverServices();
                }

                @Override
                public void onServicesDiscovered(BluetoothGatt gatt, int status) {
                    BluetoothGattService svc = gatt.getService(FEBE_SVC_1);
                    if (svc == null) svc = gatt.getService(FEBE_SVC_2);
                    if (svc == null) {
                        closeBle();
                        if (fallbackToLeScan) {
                            BluetoothAdapter ad = adapter();
                            if (ad != null) {
                                startBriefBleScan(ad, devName);
                                return;
                            }
                        }
                        emit("ERR|noproto|FEBE service missing");
                        return;
                    }
                    BluetoothGattCharacteristic ch = svc.getCharacteristic(CHAR_SECURE);
                    if (ch == null) ch = svc.getCharacteristic(CHAR_PLAIN);
                    if (ch == null) {
                        emit("ERR|noproto|BMAP characteristic missing");
                        closeBle();
                        return;
                    }
                    activeChar = ch;
                    opened.set(true);
                    gatt.setCharacteristicNotification(ch, true);
                    BluetoothGattDescriptor cccd = ch.getDescriptor(CCCD_UUID);
                    if (cccd != null) {
                        if (Build.VERSION.SDK_INT >= 33) {
                            gatt.writeDescriptor(cccd, BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
                        } else {
                            cccd.setValue(BluetoothGattDescriptor.ENABLE_NOTIFICATION_VALUE);
                            gatt.writeDescriptor(cccd);
                        }
                    } else {
                        emit("OPEN|BLE|" + address + "|" + devName);
                    }
                }

                @Override
                public void onDescriptorWrite(BluetoothGatt gatt, BluetoothGattDescriptor descriptor, int status) {
                    emit("OPEN|BLE|" + address + "|" + devName);
                }

                @Override
                public void onCharacteristicChanged(BluetoothGatt gatt, BluetoothGattCharacteristic ch, byte[] value) {
                    if (value != null && value.length > 0) {
                        emit("RX|" + toHex(value, value.length));
                    }
                }

                @Override
                @SuppressWarnings("deprecation")
                public void onCharacteristicChanged(BluetoothGatt gatt, BluetoothGattCharacteristic ch) {
                    if (Build.VERSION.SDK_INT < 33) {
                        byte[] v = ch.getValue();
                        if (v != null && v.length > 0) {
                            emit("RX|" + toHex(v, v.length));
                        }
                    }
                }
            }, BluetoothDevice.TRANSPORT_LE);
        });
    }

    public void sendHex(String hex) {
        final byte[] data = fromHex(hex);
        if (data.length == 0) return;
        OutputStream out = sppOut;
        if (out != null) {
            sppWriter.execute(() -> {
                try {
                    out.write(data);
                    out.flush();
                } catch (Throwable t) {
                    emit("ERR|write|" + t.getMessage());
                }
            });
            return;
        }
        BluetoothGatt gatt = activeGatt;
        BluetoothGattCharacteristic ch = activeChar;
        if (gatt != null && ch != null) {
            mainHandler.post(() -> {
                int wType = (ch.getProperties() & BluetoothGattCharacteristic.PROPERTY_WRITE_NO_RESPONSE) != 0
                        ? BluetoothGattCharacteristic.WRITE_TYPE_NO_RESPONSE
                        : BluetoothGattCharacteristic.WRITE_TYPE_DEFAULT;
                if (Build.VERSION.SDK_INT >= 33) {
                    gatt.writeCharacteristic(ch, data, wType);
                } else {
                    ch.setWriteType(wType);
                    ch.setValue(data);
                    gatt.writeCharacteristic(ch);
                }
            });
        }
    }

    public void openBtSettings(String unused) {
        try {
            Intent i = new Intent(Settings.ACTION_BLUETOOTH_SETTINGS);
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            getContext().startActivity(i);
        } catch (Throwable ignored) {
        }
    }

    public void disconnectNow(String unused) {
        BluetoothAdapter ad = adapter();
        if (ad != null && hasScanPerm()) {
            stopActiveScan(ad.getBluetoothLeScanner());
        }
        closeSpp();
        closeBle();
    }

    private void closeSpp() {
        sppOut = null;
        BluetoothSocket s = sppSocket;
        sppSocket = null;
        if (s != null) {
            try { s.close(); } catch (Throwable ignored) {}
        }
    }

    private void closeBle() {
        activeChar = null;
        BluetoothGatt g = activeGatt;
        activeGatt = null;
        if (g != null) {
            try { g.disconnect(); g.close(); } catch (Throwable ignored) {}
        }
    }

    @Override
    protected void onDetachedFromWindow() {
        super.onDetachedFromWindow();
    }

    private static String toHex(byte[] buf, int len) {
        char[] hexChars = "0123456789abcdef".toCharArray();
        char[] out = new char[len * 2];
        for (int i = 0; i < len; i++) {
            int v = buf[i] & 0xFF;
            out[i * 2] = hexChars[v >>> 4];
            out[i * 2 + 1] = hexChars[v & 0x0F];
        }
        return new String(out);
    }

    private static byte[] fromHex(String s) {
        if (s == null || (s.length() & 1) != 0) return new byte[0];
        int n = s.length() / 2;
        byte[] out = new byte[n];
        for (int i = 0; i < n; i++) {
            int hi = Character.digit(s.charAt(i * 2), 16);
            int lo = Character.digit(s.charAt(i * 2 + 1), 16);
            if (hi < 0 || lo < 0) return new byte[0];
            out[i] = (byte) ((hi << 4) | lo);
        }
        return out;
    }
}

package bmap

import (
	"context"
	"sync"
	"testing"
)

func TestPacketFramingAndSegmentation(t *testing.T) {
	p1 := Get(FBlockProductInfo, FuncProductIDVariant)
	p2 := SetGet(FBlockAudioModes, FuncAudioSettings, 10, 0, 1, 1, 1)
	stream := append(append([]byte{}, p1...), p2...)

	decoded := DecodeAll(stream)
	if len(decoded) != 2 {
		t.Fatalf("expected 2 packets, got %d", len(decoded))
	}
	if decoded[0].Key() != "0.3" || decoded[0].Op != OpGet {
		t.Fatalf("unexpected first packet: %+v", decoded[0])
	}
	if decoded[1].Key() != "31.10" || decoded[1].Op != OpSetGet || len(decoded[1].Payload) != 5 {
		t.Fatalf("unexpected second packet: %+v", decoded[1])
	}

	// Single-segment 0x00 prefix
	segs1 := Segment(p2, 19)
	if len(segs1) != 1 || segs1[0][0] != 0x00 {
		t.Fatalf("expected single 0x00-prefixed BLE segment, got %x", segs1)
	}

	// Multi-segment 44-byte ModeConfig write packet
	slot := ModeSlot{Index: 4, PromptID: 13, Name: "专注 Focus", CncLevel: 9}
	wb := true
	slot.WindBlock = &wb
	longPkt := SetGet(FBlockAudioModes, FuncModeConfig, EncodeModeConfig(slot, 40)...)
	segs := Segment(longPkt, 19)
	if len(segs) != 3 {
		t.Fatalf("expected 3 segments for 44B packet at 19B MTU, got %d", len(segs))
	}
	if segs[0][0] != 0x20 || segs[1][0] != 0x21 || segs[2][0] != 0x22 {
		t.Fatalf("unexpected segment headers: %02x %02x %02x", segs[0][0], segs[1][0], segs[2][0])
	}

	r := NewReassembler()
	if got := r.Push(segs[0]); got != nil {
		t.Fatalf("expected nil on partial segment 0")
	}
	if got := r.Push(segs[1]); got != nil {
		t.Fatalf("expected nil on partial segment 1")
	}
	full := r.Push(segs[2])
	if string(full) != string(longPkt) {
		t.Fatalf("reassembled mismatch: got %x want %x", full, longPkt)
	}
}

func TestManufacturerBroadcastFormats(t *testing.T) {
	// Format 0x04 ChargingCase broadcast: case 100%, left 90%, right 88%, lid open (bit6), charging (bit7)
	adCase := []byte{0x04, 0x02, (1 << 6) | (1 << 7), 100, 90, 88, 0, 0, 1, 2, 3, 4, 5, 6}
	info, ok := ParseManufacturerData(adCase)
	if !ok || !info.IsChargingCase {
		t.Fatalf("expected valid charging case broadcast, got %+v", info)
	}
	if info.CaseBattery != 100 || info.LeftBattery != 90 || info.RightBattery != 88 || !info.LidOpen || !info.ChargerConnected {
		t.Fatalf("unexpected charging case metrics: %+v", info)
	}

	// Format 0x00 Legacy big-endian QC35 0x400C
	adLegacy := []byte{0x00, 0x01, 0x40, 0x0C, 0x01, 0x80}
	info2, ok := ParseManufacturerData(adLegacy)
	if !ok || info2.ProductID != 0x400C || !info2.InPairing {
		t.Fatalf("unexpected legacy broadcast parse: %+v", info2)
	}
}

func TestOfficialCatalogAndProfiles(t *testing.T) {
	meta, ok := LookupProduct(0x400C)
	if !ok || meta.OriginalName == "" {
		t.Fatalf("expected QC35 0x400C in embedded 108-product catalog")
	}
	if prof := ProfileFor(0x4082); prof.ID != "ultra2" || prof.WindOffset != 45 {
		t.Fatalf("unexpected ultra2 profile: %+v", prof)
	}
	if prof := ProfileFor(0x4068); prof.ID != "ultra-open" || prof.Supports("cnc") {
		t.Fatalf("expected ultra-open to skip CNC: %+v", prof)
	}
}

func TestCodecsBatteryEQSourcesAndOnHead(t *testing.T) {
	// Battery [2.2] with 1260 minutes (21h) remaining on Main component 0
	bat := ParseBattery([]byte{90, 0x04, 0xEC, 0x00})
	if len(bat) != 1 || bat[0].Level != 90 || bat[0].RemainingMinutes != 1260 {
		t.Fatalf("unexpected battery parse: %+v", bat)
	}

	// 3-Band signed EQ: Bass +4, Mid 0, Treble -2
	eq := ParseEQ([]byte{0xF6, 0x0A, 0x04, 0, 0xF6, 0x0A, 0x00, 1, 0xF6, 0x0A, 0xFE, 2})
	if len(eq) != 3 || eq[0].Current != 4 || eq[1].Current != 0 || eq[2].Current != -2 {
		t.Fatalf("unexpected EQ parse: %+v", eq)
	}

	// Paired device list [4.4]: 3 devices, first two connected (mask 0x03)
	rawSources := []byte{
		0x03,
		0xAA, 0xBB, 0xCC, 0x11, 0x22, 0x33,
		0xAA, 0xBB, 0xCC, 0x44, 0x55, 0x66,
		0xAA, 0xBB, 0xCC, 0x77, 0x88, 0x99,
	}
	srcs := ParseDeviceList(rawSources)
	if len(srcs) != 3 || !srcs[0].Connected || !srcs[1].Connected || srcs[2].Connected {
		t.Fatalf("unexpected source list parse: %+v", srcs)
	}

	// On-Head [1.16] with AutoTransparency supported & enabled
	oh, ok := ParseOnHead([]byte{0x0F, 0x05})
	if !ok || !oh.SupportsAutoTrans || !oh.AutoTransparency || !oh.AutoPlay || oh.AutoAnswer {
		t.Fatalf("unexpected on-head parse: %+v", oh)
	}
}

func TestSimulatedSessionBootstrapAndDirectControls(t *testing.T) {
	sim := NewSimulatedHeadset(SimPresetUltra2)
	diag := NewDiagLogger(t.TempDir())
	probe := NewProbeReport()

	var latestMu sync.Mutex
	var latest DeviceState
	sess := NewSession(sim, "Bose QC Ultra 2", probe, diag, func(st DeviceState) {
		latestMu.Lock()
		latest = st
		latestMu.Unlock()
	})
	sim.Attach(sess.OnRawChunk)
	defer sess.Close()

	ctx := context.Background()
	if err := sess.Bootstrap(ctx); err != nil {
		t.Fatalf("Bootstrap failed: %v", err)
	}

	st := sess.Snapshot()
	if !st.Ready || st.ProductID != 0x4082 || !st.HasCNC || !st.HasSpatial || !st.HasSources || !st.HasEQ || !st.HasVolume {
		t.Fatalf("incomplete Ultra 2 capabilities after bootstrap: %+v", st)
	}
	if len(st.Sources) != 3 {
		t.Fatalf("expected 3 paired multipoint sources, got %d", len(st.Sources))
	}

	// 1st-level Noise + Wind direct mutation
	if err := sess.SetNoiseLevel(ctx, 6, true); err != nil {
		t.Fatalf("SetNoiseLevel failed: %v", err)
	}
	if sess.Snapshot().CncStep != 6 || !sess.Snapshot().WindBlock {
		t.Fatalf("expected CNC=6 & WindBlock=true, got %+v", sess.Snapshot())
	}

	// 1st-level Multipoint source toggle
	targetMAC := st.Sources[2].MAC
	if err := sess.TogglePairedSource(ctx, targetMAC, true); err != nil {
		t.Fatalf("TogglePairedSource failed: %v", err)
	}
	if !sess.Snapshot().Sources[2].Connected {
		t.Fatalf("expected 3rd source connected after 1-tap toggle")
	}

	// Diagnostics dump verification
	latestMu.Lock()
	finalSnap := latest
	latestMu.Unlock()
	report := diag.Dump(probe.FormatSummary(finalSnap.Name, finalSnap.ProfileID, finalSnap.TransportKind))
	if len(report) < 200 {
		t.Fatalf("expected rich probe + JSONL diagnostics dump, got %d bytes", len(report))
	}
}

type flakyBLETestWire struct {
	sim          *SimulatedHeadset
	mu           sync.Mutex
	droppedFirst bool
	chunkCount   int
	maxChunkLen  int
}

func (w *flakyBLETestWire) Kind() string         { return "BLE" }
func (w *flakyBLETestWire) UseBLESegments() bool { return true }
func (w *flakyBLETestWire) MaxWritePayload() int { return 180 }
func (w *flakyBLETestWire) Close() error         { return w.sim.Close() }
func (w *flakyBLETestWire) SendRaw(chunk []byte) error {
	w.mu.Lock()
	w.chunkCount++
	if len(chunk) > w.maxChunkLen {
		w.maxChunkLen = len(chunk)
	}
	if !w.droppedFirst {
		w.droppedFirst = true
		w.mu.Unlock()
		return nil
	}
	w.mu.Unlock()
	return w.sim.SendRaw(chunk)
}

func TestBLESessionWakeupRetryAndDynamicMTU(t *testing.T) {
	sim := NewSimulatedHeadset(SimPresetUltra2)
	wire := &flakyBLETestWire{sim: sim}
	sess := NewSession(wire, "Bose Headphones", NewProbeReport(), NewDiagLogger(t.TempDir()), nil)
	sim.Attach(sess.OnRawChunk)
	defer sess.Close()

	ctx := context.Background()
	if err := sess.Bootstrap(ctx); err != nil {
		t.Fatalf("BLE Bootstrap with first-packet drop failed: %v", err)
	}
	st := sess.Snapshot()
	if !st.Ready || st.ProductID != 0x4082 {
		t.Fatalf("expected Ready Ultra2 after BLE retry, got %+v", st)
	}

	wb := true
	sp := uint8(1)
	anc := true
	err := sess.SaveCustomMode(ctx, ModeSlot{
		Index:       4,
		PromptID:    7,
		Editable:    true,
		Configured:  true,
		Favorite:    true,
		Name:        "Commute",
		CncLevel:    8,
		SpatialMode: &sp,
		WindBlock:   &wb,
		AncToggle:   &anc,
	}, true)
	if err != nil {
		t.Fatalf("SaveCustomMode over dynamic-MTU BLE failed: %v", err)
	}
	wire.mu.Lock()
	maxLen := wire.maxChunkLen
	wire.mu.Unlock()
	if maxLen < 40 {
		t.Fatalf("expected dynamic 180B MTU to send 44B ModeConfig in single >=40B chunk, got maxChunkLen=%d", maxLen)
	}
}

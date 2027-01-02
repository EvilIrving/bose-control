package main

import (
	"errors"

	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/locales"
)

const lifetimeProductID = "cain.com.bosecontrol.lifetime"

func (a *boseApp) canPurchasePatronage(cx *core.Scope) bool {
	if a.forceShowPatronage {
		return true
	}
	osKind := cx.Env().OS()
	return (osKind == core.OSIOS || osKind == core.OSMacOS) && cx.Env().CanPurchase()
}

func (a *boseApp) initPatronage(cx *core.Scope) {
	if !cx.Env().CanPurchase() {
		return
	}
	cx.OnPurchaseUpdate(func(t core.Transaction) {
		if t.Verified && t.ProductID == lifetimeProductID {
			a.markPatronVerified()
			cx.FinishTransaction(t.ID, nil)
		}
	})
	cx.CurrentEntitlements(func(txs []core.Transaction, err error) {
		if err != nil {
			return
		}
		for _, t := range txs {
			if t.Verified && t.ProductID == lifetimeProductID {
				a.markPatronVerified()
			}
		}
	})
	cx.Products([]string{lifetimeProductID}, func(products []core.Product, err error) {
		if err != nil {
			return
		}
		for _, p := range products {
			if p.ID == lifetimeProductID && p.DisplayPrice != "" {
				a.patronPrice.Set(p.DisplayPrice)
			}
		}
	})
}

func (a *boseApp) markPatronVerified() {
	a.isPatron.Set(true)
	if a.cx != nil {
		_ = a.cx.Storage().SetItem("patron.lifetime", "1")
	}
}

func (a *boseApp) purchaseLifetimeTip() {
	if a.cx == nil || a.patronBusy.Get() {
		return
	}
	if a.forceShowPatronage && !a.cx.Env().CanPurchase() {
		a.markPatronVerified()
		return
	}
	if !a.cx.Env().CanPurchase() {
		return
	}
	a.patronBusy.Set(true)
	a.cx.Purchase(lifetimeProductID, core.PurchaseOptions{}, func(t core.Transaction, err error) {
		a.patronBusy.Set(false)
		if errors.Is(err, core.PurchaseCancelled) || errors.Is(err, core.PurchasePending) || err != nil {
			return
		}
		if t.Verified && t.ProductID == lifetimeProductID {
			a.markPatronVerified()
			a.cx.FinishTransaction(t.ID, nil)
		}
	})
}

func (a *boseApp) restorePatronage() {
	if a.cx == nil || a.patronBusy.Get() || !a.cx.Env().CanPurchase() {
		return
	}
	a.patronBusy.Set(true)
	a.cx.SyncPurchases(func(err error) {
		if err != nil {
			a.patronBusy.Set(false)
			return
		}
		a.cx.CurrentEntitlements(func(txs []core.Transaction, err error) {
			a.patronBusy.Set(false)
			if err != nil {
				return
			}
			for _, t := range txs {
				if t.Verified && t.ProductID == lifetimeProductID {
					a.markPatronVerified()
				}
			}
		})
	})
}

func (a *boseApp) patronButtonLabel(cx *core.Scope) string {
	if price := a.patronPrice.Get(); price != "" {
		return locales.PrefSupportBuyPrice(cx, price)
	}
	return locales.PrefSupportBuyBtn(cx)
}

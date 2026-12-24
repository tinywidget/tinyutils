package ui

import (
	"cmp"
	"slices"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/prefs"
	"tinyutils/wifi"
)

// wifiPage shows the networks around and joins one. It follows tinywidget's
// Wi-Fi example.
type wifiPage struct {
	tw.Scaffold
	page     *Page
	networks []wifi.Network // each name once, the strongest first
	busy     *tw.Value[bool]
	header   tw.ListTile
	forget   tw.TextButton
	list     tw.ListView
	field    *tw.TextField // for the password, when it was asked for
}

func (p *Page) newWifiPage() *wifiPage {
	w := &wifiPage{page: p, busy: tw.NewValue(false)}
	w.header.Title = "Connection"
	w.header.Trailing = &tw.Visibility{Visible: w.busy, Child: &tw.CircularProgressIndicator{Diameter: 48}}
	w.forget.Label = "Forget this network"
	w.list.ItemBuilder = w.row
	w.AppBar = &tw.AppBar{Title: "Wi-Fi", Actions: []tw.Widget{&tw.IconButton{Icon: icons.Refresh, OnPressed: w.scan}}}
	w.Body = &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
		&w.header, &w.forget, &tw.Divider{}, &tw.Expanded{Child: &w.list},
	}}
	return w
}

func (w *wifiPage) Mount() {
	w.page.wifi = w
	w.showStatus()
	w.scan()
}

func (w *wifiPage) Unmount() { w.page.wifi = nil }

func (w *wifiPage) showStatus() {
	subtitle(&w.header, wifi.Board.Line())
	w.forget.OnPressed = nil // grey
	if prefs.Now.SSID != "" || wifi.Board.Radio.Status().State != wifi.Disconnected {
		w.forget.OnPressed = w.askForget
	}
	w.forget.MarkPaint()
	if w.networks == nil && !wifi.Board.Busy() { // the first search had to wait
		w.scan()
	}
}

func (w *wifiPage) scan() {
	if w.busy.Get() {
		return
	}
	if wifi.Board.Busy() { // a scan would disturb it
		if w.networks != nil {
			w.App().ShowSnackBar("Not while connecting. Try again in a moment")
		}
		return
	}
	w.busy.Set(true)
	wifi.Board.Scan(func(found []wifi.Network, err error) {
		w.busy.Set(false)
		if w.App() == nil { // closed meanwhile
			return
		}
		w.networks = tidy(found)
		if err != nil {
			w.App().ShowSnackBar("The search failed: " + err.Error())
		}
		w.list.ItemCount = len(w.networks)
		w.list.Refresh()
	})
}

// tidy sorts networks by strength, and drops hidden ones and second access
// points of the same network. It never returns nil.
func tidy(found []wifi.Network) []wifi.Network {
	found = slices.Clone(found)
	slices.SortStableFunc(found, func(a, b wifi.Network) int { return cmp.Compare(b.Signal, a.Signal) })
	list := []wifi.Network{}
	for _, n := range found {
		if n.SSID != "" && !slices.ContainsFunc(list, func(m wifi.Network) bool { return m.SSID == n.SSID }) {
			list = append(list, n)
		}
	}
	return list
}

type networkRow struct {
	tw.ListTile
	network wifi.Network
	bars    tw.Icon
}

func (w *wifiPage) row(i int, old tw.Widget) tw.Widget {
	n := w.networks[i]
	r, ok := old.(*networkRow)
	if !ok || r.network.Secure != n.Secure { // children must stay the same
		r = &networkRow{}
		r.Leading = &r.bars
		if n.Secure {
			r.Trailing = &tw.Icon{Icon: icons.Lock}
		}
		r.OnTap = func() { w.choose(r.network) }
	}
	r.network, r.Title = n, n.SSID
	r.bars.Icon = bars(n.Signal)
	return r
}

func bars(dBm int) *paint.Icon {
	switch {
	case dBm >= -55:
		return icons.Wifi4
	case dBm >= -67:
		return icons.Wifi3
	case dBm >= -78:
		return icons.Wifi2
	}
	return icons.Wifi1
}

func (w *wifiPage) choose(n wifi.Network) {
	switch st := wifi.Board.Radio.Status(); {
	case w.busy.Get() || wifi.Board.Busy():
		w.App().ShowSnackBar("One moment, still busy")
	case st.State == wifi.Connected && st.SSID == n.SSID:
		w.App().ShowSnackBar("Already connected")
	case n.Secure:
		w.App().Push(w.passwordPage(n.SSID))
	default:
		w.connect(n.SSID, "", true, func() {}, func(problem string) {
			w.App().ShowDialog(&tw.AlertDialog{
				Title: "Not connected", Text: problem,
				Actions: []tw.Widget{&tw.TextButton{Label: "OK", OnPressed: func() { w.App().Pop() }}},
			})
		})
	}
}

func (w *wifiPage) passwordPage(ssid string) tw.Widget {
	problem, keep := tw.NewValue(""), tw.NewValue(true)
	field := &tw.TextField{Label: "Password", ObscureText: true, MaxLength: 63, Error: problem}
	w.field = field
	send := func() {
		password := field.Controller.Text()
		if len(password) < 8 {
			problem.Set("Wi-Fi passwords have at least 8 characters")
			return
		}
		w.App().Unfocus()
		w.connect(ssid, password, keep.Get(), func() { w.App().Pop() }, problem.Set)
	}
	field.OnChanged = func(string) { problem.Set("") }
	field.OnSubmitted = func(string) { send() }
	return &tw.Scaffold{
		AppBar: &tw.AppBar{Title: ssid},
		Body: &tw.Builder{Builder: func(t *tw.Theme) tw.Widget {
			return &tw.SingleChildScrollView{Child: &tw.Padding{Padding: tw.All(t.Px(24)), Child: &tw.Column{
				MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisStretch, Spacing: t.Px(16),
				Children: []tw.Widget{
					field,
					&tw.Row{Children: []tw.Widget{
						&tw.Checkbox{Value: keep},
						&tw.Expanded{Child: &tw.Text{Data: "Remember it on this device, without encryption", Style: tw.BodySmall}},
					}},
					&tw.FilledButton{Label: "Connect", OnPressed: send},
				},
			}}}
		}},
	}
}

// connect joins a network while a dialog shows that this takes time. Then it
// calls joined, or failed with the reason.
func (w *wifiPage) connect(ssid, password string, keep bool, joined func(), failed func(problem string)) {
	app := w.App()
	wait := &tw.AlertDialog{
		Title: "Connecting", Persistent: true,
		Content: &tw.Row{Spacing: 24, Children: []tw.Widget{
			&tw.CircularProgressIndicator{},
			&tw.Expanded{Child: &tw.Text{Data: "This can take up to a minute.", Style: tw.BodySmall}},
		}},
	}
	app.ShowDialog(wait)
	wifi.Board.Join(ssid, password, keep, func(err error) {
		if wait.App() == nil { // Escape on a PC closed it, or an alarm is above it
			return
		}
		app.Pop()
		if err != nil {
			failed(wifi.Explain(err))
			return
		}
		joined()
		app.ShowSnackBar("Connected to " + ssid)
	})
}

func (w *wifiPage) askForget() {
	app := w.App()
	app.ShowDialog(&tw.AlertDialog{
		Title: "Forget this network?",
		Text:  "This disconnects, and erases its password from the device.",
		Actions: []tw.Widget{
			&tw.TextButton{Label: "Cancel", OnPressed: app.Pop},
			&tw.TextButton{Label: "Forget", OnPressed: func() {
				app.Pop()
				if err := wifi.Board.Forget(); err != nil {
					app.ShowSnackBar("The password could not be erased: " + err.Error())
				}
			}},
		},
	})
}

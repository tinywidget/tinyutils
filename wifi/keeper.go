package wifi

import (
	"time"

	"tinyutils/clock"
	"tinyutils/prefs"
)

// Keeper keeps the board on the network that the person chose, and the clock
// right. All methods but Work belong to the app's goroutine.
type Keeper struct {
	Radio Radio // nil if the board has none that works yet
	// Post runs a function on the app's goroutine.
	Post func(func())
	// Fetch asks for the time; clock.Fetch if nil.
	Fetch func() (time.Duration, error)
	// Changed, if set, is called after any change that Line tells of.
	Changed func()

	jobs     chan func()
	joining  bool // a join was asked for and isn't over
	next     time.Time
	fetching bool
	refetch  time.Time
}

// Board is the one Keeper there is. Package run sets it up.
var Board = &Keeper{}

const (
	retryEvery = 30 * time.Second
	fetchAgain = time.Minute   // after it failed
	fetchEvery = 6 * time.Hour // the board's own clock isn't exact
)

// Start has to be called before anything else.
func (k *Keeper) Start() {
	k.jobs = make(chan func(), 4)
	if k.Fetch == nil {
		k.Fetch = clock.Fetch
	}
	if k.Radio != nil {
		k.Radio.OnChange(func() { k.Post(k.changed) })
	}
}

// Work does what takes long. It needs a goroutine to itself, and never returns.
func (k *Keeper) Work() {
	for job := range k.jobs {
		job()
	}
}

// run does job on Work's goroutine, and then calls done on the app's.
func (k *Keeper) run(job func() error, done func(error)) {
	select {
	case k.jobs <- func() {
		err := job()
		k.Post(func() { done(err) })
	}:
	default: // a person can't ask for so much at a time
		done(ErrBusy)
	}
}

func (k *Keeper) changed() {
	if k.Changed != nil {
		k.Changed()
	}
}

// Busy reports whether it is joining a network just now.
func (k *Keeper) Busy() bool {
	return k.joining || k.Radio != nil && k.Radio.Status().State == Connecting
}

// Tick joins the saved network, also again when it got lost, and fetches the
// time. It has to be called every second or so.
func (k *Keeper) Tick(now time.Time) {
	if k.Radio == nil {
		return
	}
	st := k.Radio.Status()
	switch {
	case k.joining || now.Before(k.next):
	case st.State == Lost:
		k.join(now, k.Radio.Reconnect)
	case st.State == Disconnected && prefs.Now.SSID != "":
		ssid, password := prefs.Now.SSID, prefs.Now.Password
		k.join(now, func() error { return k.Radio.Connect(ssid, password) })
	}
	if st.State == Connected && !k.fetching && !now.Before(k.refetch) {
		k.fetching = true
		var by time.Duration
		k.run(
			func() (err error) {
				by, err = k.Fetch()
				return err
			},
			func(err error) {
				k.fetching = false
				if err != nil {
					k.refetch = now.Add(fetchAgain)
					return
				}
				k.refetch = now.Add(fetchEvery)
				clock.Correct(by)
				k.changed()
			})
	}
}

func (k *Keeper) join(now time.Time, how func() error) {
	k.joining = true
	k.run(how, func(error) {
		k.joining, k.next = false, now.Add(retryEvery)
		k.changed()
	})
	k.changed()
}

// Scan looks for networks and gives them to done.
func (k *Keeper) Scan(done func([]Network, error)) {
	var found []Network
	k.run(
		func() (err error) {
			found, err = k.Radio.Scan()
			return err
		},
		func(err error) { done(found, err) })
}

// Join joins a network. If that works and keep is true, it is the one to join
// from now on, also after a restart.
func (k *Keeper) Join(ssid, password string, keep bool, done func(error)) {
	if k.joining {
		done(ErrBusy)
		return
	}
	k.joining = true
	k.run(
		func() error { return k.Radio.Connect(ssid, password) },
		func(err error) {
			k.joining = false
			if err == nil {
				prefs.Now.SSID, prefs.Now.Password = "", ""
				if keep {
					prefs.Now.SSID, prefs.Now.Password = ssid, password
				}
				prefs.Save()
				k.refetch = time.Time{}
			}
			done(err)
			k.changed()
		})
}

// Forget leaves the network and erases its password. An error means that this
// could not be erased.
func (k *Keeper) Forget() error {
	prefs.Now.SSID, prefs.Now.Password = "", ""
	err := prefs.SaveNow()
	k.run(k.Radio.Disconnect, func(error) { k.changed() })
	k.changed()
	return err
}

// Line says in a few words how the connection is.
func (k *Keeper) Line() string {
	if k.Radio == nil {
		return "Not available on this board yet"
	}
	st := k.Radio.Status()
	switch {
	case st.State == Connected:
		return st.SSID
	case st.State == Failed:
		return "The radio has stopped working"
	case st.State == Connecting || k.joining:
		return "Connecting…"
	case st.State == Lost:
		return st.SSID + " is out of reach"
	case prefs.Now.SSID != "":
		return prefs.Now.SSID + " didn't answer. Trying again soon"
	}
	return "Not connected"
}

package ui

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyutils/look"
	"tinyutils/solitaire/klondike"
)

const glideTime = 180 * time.Millisecond

// table shows a game. Each card is a small widget of its own, because the
// toolkit repaints whole widgets. The touch handling is all here.
type table struct {
	tw.Node
	game  *klondike.Game
	cards [klondike.Deck]*card         // one by one, as a board may have no big piece of memory left
	order [klondike.Deck]klondike.Card // the last one is on top
	slots [klondike.Piles]slot
	suits pictures

	cardW, cardH, gap int
	round             int // the radius of a card's corners

	onTap  func(from klondike.Pile, n int)
	onDrop func(from klondike.Pile, n int, to klondike.Pile)

	// The finger is on the top n cards of from, or on nothing if n is 0. On the
	// stock, n is 1.
	from       klondike.Pile
	n          int
	dragging   bool
	locked     bool // because the game finishes by itself
	down, last paint.Point

	frames look.Frames // while cards glide
}

func newTable() *table {
	b := &table{}
	b.frames.Each = b.glide
	// Not range b.cards: TinyGo copies an array for that, in every frame.
	for i := range len(b.cards) {
		b.cards[i] = &card{table: b, id: klondike.Card(i)}
		b.order[i] = klondike.Card(i)
	}
	for i := range len(b.slots) {
		b.slots[i].table, b.slots[i].pile = b, klondike.Pile(i)
	}
	return b
}

func (b *table) ChildCount() int { return len(b.slots) + len(b.order) }

func (b *table) ChildAt(i int) tw.Widget {
	if i < len(b.slots) {
		return &b.slots[i]
	}
	return b.cards[b.order[i-len(b.slots)]]
}

func (b *table) Layout(c tw.Constraints) tw.Size {
	t, s := b.Theme(), tw.Size{W: c.MaxW, H: c.MaxH}
	gap := t.Px(4)
	w := (s.W - (klondike.Columns-1)*gap) / klondike.Columns
	if w != b.cardW || gap != b.gap || s != b.Size() {
		b.cardW, b.cardH, b.gap, b.round = w, w*7/5, gap, t.Px(8)
		b.suits.make(t.Px(20)&^1, t.Px(36)&^1)
		b.settle(s, false)
	}
	b.arrange()
	for i := range len(b.slots) {
		b.slots[i].place()
	}
	for i := range len(b.cards) {
		c := b.cards[i]
		tw.LayoutChild(c, tw.Tight(c.see.W, c.see.H))
		tw.PlaceChild(c, c.at.X, c.at.Y)
	}
	return s
}

// show starts another game.
func (b *table) show(g *klondike.Game) {
	b.game, b.n, b.dragging = g, 0, false
	b.update(false)
}

// update brings the cards to where they are in the game now. Those that
// changed the pile glide there, if they may.
func (b *table) update(glide bool) {
	if b.cardW == 0 {
		return // Layout does it
	}
	b.settle(b.Size(), glide)
	b.MarkLayout()
}

func (b *table) settle(s tw.Size, glide bool) {
	for p := range klondike.Piles {
		cards, down := b.game.Cards(p), b.game.Down(p)
		at, face, closed := b.spread(p, s.H)
		for i, id := range cards {
			c := b.cards[id]
			moved := c.pile != p
			if up := i >= down; c.up != up {
				c.up = up
				c.MarkPaint()
			}
			c.pile, c.to = p, at
			switch {
			case glide && moved:
				b.send(c)
			case !c.gliding && !c.held:
				c.at = at
			case !glide:
				c.at, c.gliding, c.held = at, false, false
			}
			switch {
			case p == klondike.Waste:
				if i >= len(cards)-b.fanned() {
					at.X += face
				}
			case p >= klondike.Column && i < down:
				at.Y += closed
			case p >= klondike.Column:
				at.Y += face
			}
		}
	}
}

// send lets a card glide to its place from where it is now.
func (b *table) send(c *card) {
	c.held = false
	c.gliding = c.at != c.to
	if c.gliding {
		c.start, c.began = c.at, b.App().Clock()
		b.frames.Start(b.App())
	}
}

// fanned is how many cards of the waste lie next to each other.
func (b *table) fanned() int { return b.game.Draw }

// spot is where an empty pile is.
func (b *table) spot(p klondike.Pile) paint.Point {
	column, top := 0, 0
	switch {
	case p == klondike.Waste:
		column = 1
	case p >= klondike.Column:
		column, top = int(p-klondike.Column), b.cardH+3*b.gap
	case p >= klondike.Foundation:
		column = 3 + int(p-klondike.Foundation)
	}
	return paint.Point{X: column * (b.cardW + b.gap), Y: top}
}

// spread returns where the first card of a pile is, and how far the next one
// is from one that is face up or down. In a long column they are closer
// together, so that all fit.
func (b *table) spread(p klondike.Pile, high int) (at paint.Point, face, closed int) {
	at = b.spot(p)
	if p == klondike.Waste {
		return at, (b.cardW + b.gap) / 2, 0
	}
	if p < klondike.Column {
		return at, 0, 0
	}
	t := b.Theme()
	face, closed = t.Px(36), t.Px(14)
	down := b.game.Down(p)
	up := max(len(b.game.Cards(p))-down-1, 0)
	room := high - at.Y - b.cardH
	if down*closed+up*face > room {
		closed = t.Px(5)
		if up > 0 {
			face = min(face, (room-down*closed)/up)
		}
	}
	return at, face, closed
}

// arrange puts the cards that move above the others, and finds how much can
// be seen of each one. What another card covers isn't painted.
func (b *table) arrange() {
	at := 0
	for _, moving := range [2]bool{false, true} {
		for p := range klondike.Piles {
			for _, id := range b.game.Cards(p) {
				if b.cards[id].moving() == moving {
					b.order[at] = id
					at++
				}
			}
		}
	}
	for p := range klondike.Piles {
		cards := b.game.Cards(p)
		for i, id := range cards {
			c := b.cards[id]
			c.see = tw.Size{W: b.cardW, H: b.cardH}
			if i == len(cards)-1 {
				continue
			}
			above := b.cards[cards[i+1]]
			if c.moving() && !above.moving() {
				continue
			}
			dx, dy := above.at.X-c.at.X, above.at.Y-c.at.Y
			switch { // the corners of the one above are round, so show a bit more
			case dx == 0 && dy == 0:
				c.see = tw.Size{}
			case dx == 0 && dy > 0:
				c.see.H = min(dy+b.round, b.cardH)
			case dy == 0 && dx > 0:
				c.see.W = min(dx+b.round, b.cardW)
			}
		}
	}
}

// glide moves cards on in every frame, until all are where they belong.
func (b *table) glide(now time.Time) bool {
	again, changed := false, false
	for i := range len(b.cards) {
		c := b.cards[i]
		if !c.gliding {
			continue
		}
		changed = true
		gone := float32(now.Sub(c.began)) / float32(glideTime)
		if gone >= 1 {
			c.at, c.gliding = c.to, false
			continue
		}
		again = true
		left := (1 - gone) * (1 - gone) // fast at first, then slower
		c.at.X = c.to.X + int(float32(c.start.X-c.to.X)*left)
		c.at.Y = c.to.Y + int(float32(c.start.Y-c.to.Y)*left)
	}
	if changed {
		b.MarkLayout()
	}
	return again
}

// find returns the pile at x, y, and which of its cards from the top it is, or
// 0 for an empty pile.
func (b *table) find(at paint.Point) (p klondike.Pile, n int, ok bool) {
	half := (b.gap + 1) / 2
	for p := range klondike.Piles {
		cards := b.game.Cards(p)
		for i := len(cards) - 1; i >= 0; i-- {
			if b.area(b.cards[cards[i]].to, half).Contains(at) {
				return p, len(cards) - i, true
			}
		}
		if len(cards) == 0 && b.area(b.spot(p), half).Contains(at) {
			return p, 0, true
		}
	}
	return 0, 0, false
}

// area is a card's place at p, with some more around it.
func (b *table) area(p paint.Point, more int) paint.Rect {
	return paint.Rect{X0: p.X - more, Y0: p.Y - more, X1: p.X + b.cardW + more, Y1: p.Y + b.cardH + more}
}

// Pointer comes in every frame while a finger is down, moving or not.
func (b *table) Pointer(e tw.PointerEvent) {
	at := paint.Point{X: e.X, Y: e.Y}
	switch e.Kind {
	case tw.PointerDown:
		p, n, ok := b.find(at)
		b.n, b.dragging = 0, false
		switch {
		case b.locked || !ok:
		case p == klondike.Stock:
			b.from, b.n = p, 1
		case b.game.CanTake(p, n):
			b.from, b.n = p, n
		}
		b.down, b.last = at, at
	case tw.PointerMove:
		b.drag(at)
	case tw.PointerUp:
		b.drag(at)
		from, n := b.from, b.n
		b.n = 0
		switch {
		case n == 0:
		case b.dragging:
			b.dragging = false
			if to, ok := b.target(from, n); ok {
				b.onDrop(from, n, to)
			} else {
				b.back(from, n)
			}
		default:
			b.onTap(from, n)
		}
	default:
		b.letGo()
	}
}

// letGo ends a touch without a move.
func (b *table) letGo() {
	if b.dragging {
		b.back(b.from, b.n)
	}
	b.n, b.dragging = 0, false
}

// held returns the top n cards of a pile.
func (b *table) held(from klondike.Pile, n int) []klondike.Card {
	cards := b.game.Cards(from)
	return cards[len(cards)-n:]
}

func (b *table) back(from klondike.Pile, n int) {
	for _, id := range b.held(from, n) {
		b.send(b.cards[id])
	}
	b.MarkLayout()
}

// drag lets the cards follow the finger, once it has moved far enough.
func (b *table) drag(at paint.Point) {
	dx, dy := at.X-b.down.X, at.Y-b.down.Y
	if slop := b.Theme().DragSlop; !b.dragging && max(dx, -dx, dy, -dy) <= slop {
		return
	}
	if b.n == 0 || b.from == klondike.Stock || b.dragging && at == b.last {
		return
	}
	b.dragging, b.last = true, at
	for _, id := range b.held(b.from, b.n) {
		c := b.cards[id]
		c.held, c.gliding = true, false
		c.at = paint.Point{X: c.to.X + dx, Y: c.to.Y + dy}
	}
	b.MarkLayout()
}

// target is the pile that the cards in the hand cover most, of those that
// they may go to.
func (b *table) target(from klondike.Pile, n int) (best klondike.Pile, ok bool) {
	hand := b.area(b.cards[b.held(from, n)[0]].at, 0)
	most := b.cardW * b.cardH / 5 // less is a mistake
	for p := klondike.Foundation; p < klondike.Piles; p++ {
		if !b.game.CanMove(from, n, p) {
			continue
		}
		to := b.area(b.spot(p), 0)
		if p < klondike.Column { // any of the four, they don't have to look for it
			to.X0, to.X1 = b.spot(klondike.Foundation).X, b.Size().W
		} else if cards := b.game.Cards(p); len(cards) > 0 {
			to.Y1 = b.cards[cards[len(cards)-1]].to.Y + b.cardH
		}
		if in := hand.Intersect(to); !in.Empty() && in.Area() > most {
			best, most, ok = p, in.Area(), true
		}
	}
	return best, ok
}

// card is one of the 52.
type card struct {
	tw.Node
	table *table
	id    klondike.Card
	pile  klondike.Pile
	up    bool    // one sees its face
	see   tw.Size // the part that no other card covers

	at, to  paint.Point // where it is and where it belongs
	held    bool        // by the finger
	gliding bool        // from start, since began
	start   paint.Point
	began   time.Time
}

func (c *card) moving() bool { return c.held || c.gliding }

func (c *card) Layout(l tw.Constraints) tw.Size { return tw.Size{W: l.MaxW, H: l.MaxH} }

func (c *card) Paint(to *paint.Canvas) {
	b, t := c.table, c.Theme()
	col := coloursOf(t)
	all := paint.XYWH(0, 0, b.cardW, b.cardH)
	line := max(t.Px(1), 1)
	inside := paint.Rect{X0: line, Y0: line, X1: b.cardW - line, Y1: b.cardH - line}
	to.RRect(all, b.round, col.edge)
	if !c.up {
		to.RRect(inside, b.round-line, col.back)
		in := t.Px(7)
		to.RRect(paint.Rect{X0: in, Y0: in, X1: b.cardW - in, Y1: b.cardH - in}, b.round-line, col.pattern)
		return
	}
	to.RRect(inside, b.round-line, col.face)

	tint, suit := col.black, c.id.Suit()
	if c.id.Red() {
		tint = col.red
	}
	// A line of text has room above its capitals. The two digits of 10 are
	// closer together, or there would be none left for the suit.
	f, x, y := t.Fonts[tw.TitleLarge], t.Px(4), t.Px(4)-t.Px(6)
	for _, r := range ranks[c.id.Rank()-1] {
		x = to.Rune(f, x, y, r, tint) - t.Px(3)
	}
	small, big := b.suits.small[suit], b.suits.big[suit]
	to.Icon(small, b.cardW-small.Size-t.Px(3), t.Px(6), tint)
	to.Icon(big, (b.cardW-big.Size)/2, b.cardH-big.Size-t.Px(10), tint)
}

var ranks = [klondike.Ranks]string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}

// slot is what one sees of an empty pile.
type slot struct {
	tw.Node
	table *table
	pile  klondike.Pile
}

// place hides the slot while a card lies on it, so that it isn't painted.
func (s *slot) place() {
	b, size := s.table, tw.Size{}
	cards := b.game.Cards(s.pile)
	if len(cards) == 0 || b.cards[cards[0]].moving() {
		size = tw.Size{W: b.cardW, H: b.cardH}
	}
	at := b.spot(s.pile)
	tw.LayoutChild(s, tw.Tight(size.W, size.H))
	tw.PlaceChild(s, at.X, at.Y)
}

func (s *slot) Layout(l tw.Constraints) tw.Size { return tw.Size{W: l.MaxW, H: l.MaxH} }

func (s *slot) Paint(to *paint.Canvas) {
	b, t := s.table, s.Theme()
	to.RRect(paint.XYWH(0, 0, b.cardW, b.cardH), b.round, t.Colors.SurfaceContainer)
	var i *paint.Icon
	switch {
	case s.pile == klondike.Stock:
		i = t.Icon(icons.Refresh)
	case s.pile >= klondike.Foundation && s.pile < klondike.Column:
		i = b.suits.big[s.pile-klondike.Foundation]
	default:
		return
	}
	to.Icon(i, (b.cardW-i.Size)/2, (b.cardH-i.Size)/2, t.Colors.Outline)
}

// colours are those of the cards.
type colours struct{ face, edge, black, red, back, pattern paint.Color }

var (
	light = colours{
		face: paint.Hex(0xFFFFFF), edge: paint.Hex(0xA89B8B), black: paint.Hex(0x26211C), red: paint.Hex(0xD6242A),
		back: paint.Hex(0x4C7391), pattern: paint.Hex(0x6C93B0),
	}
	dark = colours{
		face: paint.Hex(0x3A3128), edge: paint.Hex(0x756858), black: paint.Hex(0xF3ECE4), red: paint.Hex(0xFF7070),
		back: paint.Hex(0x2C4A60), pattern: paint.Hex(0x3C6079),
	}
)

func coloursOf(t *tw.Theme) *colours {
	if look.IsDark(t) {
		return &dark
	}
	return &light
}

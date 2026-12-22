package main

import "bytes"

type BattleMove struct {
	ID    int `json:"id"`
	PP    int `json:"pp"`
	MaxPP int `json:"maxPp"`
}

// Conditions is absent on older layouts. A false flag is an observed expiry.
type BattleConditions struct {
	Taunt     bool `json:"taunt"`
	Yawn      bool `json:"yawn"`
	HealBlock bool `json:"healBlock"`
	LeechSeed bool `json:"leechSeed"`
}

type BattleMon struct {
	Conditions *BattleConditions `json:"conditions,omitempty"`
	Slot       int               `json:"slot,omitempty"`
	Form       int               `json:"form"`
	Held       int               `json:"heldItem"`
	Types      []int             `json:"types,omitempty"`
	Status     *string           `json:"status,omitempty"`
	IVs        []int             `json:"ivs,omitempty"`
	EVs        []int             `json:"evs,omitempty"`
	Nature     *int              `json:"nature,omitempty"`
	Species    int               `json:"species"`
	Level      int               `json:"level"`
	HP         int               `json:"hp"`
	MaxHP      int               `json:"maxHp"`
	Ability    int               `json:"ability"`
	Stats      [5]int            `json:"stats"`
	Stages     [7]int            `json:"stages"`
	Moves      []BattleMove      `json:"moves"`
}
type BattleSide struct {
	Reflect     int  `json:"reflect,omitempty"`
	LightScreen int  `json:"lightScreen,omitempty"`
	AuroraVeil  int  `json:"auroraVeil,omitempty"`
	Tailwind    int  `json:"tailwind,omitempty"`
	StealthRock bool `json:"stealthRock,omitempty"`
	Spikes      int  `json:"spikes,omitempty"`
	ToxicSpikes int  `json:"toxicSpikes,omitempty"`
}
type BattleField struct {
	Weather      int    `json:"weather,omitempty"`
	WeatherName  string `json:"weatherName,omitempty"`
	WeatherTurns int    `json:"weatherTurns,omitempty"`
	Terrain      int    `json:"terrain,omitempty"`
	TerrainName  string `json:"terrainName,omitempty"`
	TerrainTurns int    `json:"terrainTurns,omitempty"`
	TrickRoom    int    `json:"trickRoom,omitempty"`
	Gravity      int    `json:"gravity,omitempty"`
	MagicRoom    int    `json:"magicRoom,omitempty"`
}
type BattleState struct {
	Format        string      `json:"format,omitempty"`
	Source        string      `json:"source,omitempty"`
	Active        bool        `json:"active"`
	Field         BattleField `json:"field"`
	PlayerSide    BattleSide  `json:"playerSide"`
	OpponentSide  BattleSide  `json:"opponentSide"`
	Player        *BattleMon  `json:"player,omitempty"`
	Opponent      *BattleMon  `json:"opponent,omitempty"`
	PlayerParty   []BattleMon `json:"playerParty,omitempty"`
	OpponentParty []BattleMon `json:"opponentParty,omitempty"`
}

func decodeBattleMon(r []byte, addr int) (BattleMon, bool) {
	o := addr - dsBase
	if o < 0 || o+0x140 > len(r) {
		return BattleMon{}, false
	}
	sp, maxHP, hp, ability, lvl := u16(r, o+0xc), u16(r, o+0xe), u16(r, o+0x10), u16(r, o+0x16), int(r[o+0x18])
	if sp <= 0 || sp >= 1300 || maxHP <= 0 || maxHP > 2048 || hp > maxHP || lvl < 1 || lvl > 100 {
		return BattleMon{}, false
	}
	var stats [5]int
	for i := 0; i < 5; i++ {
		stats[i] = u16(r, o+0xee+i*2)
		if stats[i] == 0 || stats[i] > 2048 {
			return BattleMon{}, false
		}
	}
	var stages [7]int
	for i := 0; i < 7; i++ {
		st := int(r[o+0xfc+i])
		if st > 12 {
			return BattleMon{}, false
		}
		stages[i] = st - 6
	}
	moves := make([]BattleMove, 0, 4)
	for i := 0; i < 4; i++ {
		mo := o + 0x104 + i*14
		id := u16(r, mo)
		if id > 0 && id < 2000 {
			moves = append(moves, BattleMove{ID: id, PP: int(r[mo+2]), MaxPP: int(r[mo+3])})
		}
	}
	return BattleMon{Species: sp, Level: lvl, HP: hp, MaxHP: maxHP, Ability: ability, Stats: stats, Stages: stages, Moves: moves}, true
}
func decodeBattle(r []byte) *BattleState {
	if len(r) != size {
		return nil
	}
	readPtr := func(a int) int {
		o := a - dsBase
		if o < 0 || o+4 > len(r) {
			return 0
		}
		p := int(u32(r, o))
		if p%4 != 0 || p < dsBase || p >= dsBase+len(r)-0x40 {
			return 0
		}
		return p
	}
	container := readPtr(0x021dd880)
	if container == 0 {
		return nil
	}
	var pp, op []BattleMon
	for i := 0; i < 6; i++ {
		if p := readPtr(container + 0x04 + i*4); p != 0 {
			if bm, ok := decodeBattleMon(r, p); ok {
				pp = append(pp, bm)
			}
		}
	}
	for i := 0; i < 6; i++ {
		if p := readPtr(container + 0x20 + i*4); p != 0 {
			if bm, ok := decodeBattleMon(r, p); ok {
				op = append(op, bm)
			}
		}
	}
	if len(pp) == 0 || len(op) == 0 {
		return nil
	}
	return &BattleState{Active: true, Player: &pp[0], Opponent: &op[0], PlayerParty: pp, OpponentParty: op}
}

// Overlay 167. The manager stores an ordered six-slot list per client
// and an independent table indexed by battle ID. Never follow a lone
// global pointer: the same DS addresses host other overlays outside battle.
var battleCode = []struct {
	off  int
	code []byte
}{
	{0x19d21c, []byte{0x89, 0, 0x40, 0x18, 0x84, 0x30, 0, 0x68, 0x70, 0x47}},
	{0x1ba626, []byte{0x28, 0x1c, 0x9e, 0x21, 0, 0x22, 0x62, 0xf6, 0x64, 0xfb}},
	{0x1d4c76, []byte{0x32, 0x48, 1, 0x60, 0x47, 0x60, 0x31, 0x48, 2, 0x27}},
}

const managerPtr = 0x1dd880

func battleLoaded(r []byte) bool {
	if len(r) != size {
		return false
	}
	for _, sig := range battleCode {
		if !bytes.Equal(r[sig.off:sig.off+len(sig.code)], sig.code) {
			return false
		}
	}
	return true
}
func battleOffset(r []byte, off, n int) int {
	if off < 0 || off > len(r)-4 {
		return -1
	}
	p := int(u32(r, off)) - dsBase
	if p < 0 || p%4 != 0 || p > len(r)-n {
		return -1
	}
	return p
}

// Status IDs also used in a/0/2/1. Keep the poison family unsplit
// until its toxic counter is independently verified.
func nativeStatus(v int) *string {
	values := [...]string{"", "par", "slp", "frz", "brn", "psn"}
	if v < 0 || v >= len(values) {
		return nil
	}
	s := values[v]
	return &s
}
func readBattle(r []byte, layout string) *BattleState {
	if !battleLoaded(r) {
		if layout == layout1010 {
			return decodeBattle(r)
		}
		return nil
	}
	c := battleOffset(r, managerPtr, 0xe4)
	if c < 0 {
		return nil
	}
	main := battleOffset(r, c, 0x42e)
	if main < 0 {
		return nil
	}
	var counts [2]int
	for _, client := range r[main+0x428 : main+0x42e] {
		if client < 2 {
			counts[client]++
		} else if client != 4 { // 0x02199EC2 initializes all six positions to 4.
			return nil
		}
	}
	if counts[0] != counts[1] || counts[0] < 1 || counts[0] > 2 {
		return nil
	}
	format := "Singles"
	if counts[0] == 2 {
		format = "Doubles"
	}
	var teams [2][]BattleMon
	for side, start := range []int{c + 4, c + 0x20} {
		n := int(r[start+24])
		if n < counts[side] || n > 6 {
			return nil
		}
		seen := 0
		for i := 0; i < n; i++ {
			a := battleOffset(r, start+4*i, 0x140)
			if a < 0 {
				return nil
			}
			id := int(r[a+0x19])
			slot := id - side*12
			if slot < 0 || slot >= 6 || seen&(1<<slot) != 0 || battleOffset(r, c+0x84+id*4, 0x140) != a {
				return nil
			}
			seen |= 1 << slot
			m, ok := decodeBattleMon(r, a+dsBase)
			if !ok {
				return nil
			}
			if len(m.Moves) == 0 {
				return nil
			}
			for _, move := range m.Moves {
				if move.MaxPP == 0 || move.PP > move.MaxPP {
					return nil
				}
			}
			m.Slot = slot + 1
			m.Held = u16(r, a+0x12)
			m.Form = int(r[a+0x1b] & 31)
			// +F8/+F9 are the two type fields populated at +0x1BAABE.
			t, u := int(r[a+0xf8]), int(r[a+0xf9])
			if t < 18 && u < 18 {
				m.Types = []int{t}
				if t != u {
					m.Types = append(m.Types, u)
				}
			}
			// Overlay 167 checks the low three bits, not the duration/owner.
			hasCondition := func(id int) bool { return u32(r, a+0x1c+4*id)&7 != 0 }
			if layout == layout110 {
				m.Conditions = &BattleConditions{Taunt: hasCondition(11), Yawn: hasCondition(14), HealBlock: hasCondition(15), LeechSeed: hasCondition(18)}
			}
			status := 0
			for k := 1; k <= 5; k++ {
				if hasCondition(k) {
					if status != 0 {
						return nil
					}
					status = k
				}
			}
			m.Status = nativeStatus(status)
			// The original PK5 may be unavailable or decrypted during an update.
			// Export only validated attributes, never the opponent's raw record.
			if p := battleOffset(r, a, 136); p >= 0 {
				if pk, ok := pokemon(r[p:p+136], 0, slot+1); ok && pk.ID == m.Species && !pk.Egg && pk.Nature < 25 {
					m.Nature = &pk.Nature
					m.IVs = pk.IVs[:]
					m.EVs = pk.EVs[:]
				}
			}
			teams[side] = append(teams[side], m)
		}
	}
	return &BattleState{Active: true, Source: "overlay167", Format: format, PlayerParty: teams[0], OpponentParty: teams[1], Player: &teams[0][0], Opponent: &teams[1][0]}
}

func planBattle(r []byte, layout string, guard, watch func(int, int)) {
	for _, sig := range battleCode {
		guard(sig.off, len(sig.code))
	}
	loaded := battleLoaded(r)
	if !loaded && layout != layout1010 {
		return
	}
	guard(managerPtr, 4)
	c := battleOffset(r, managerPtr, 0xe4)
	if c < 0 {
		return
	}
	if loaded {
		guard(c, 0xe4)
		if main := battleOffset(r, c, 0x42e); main >= 0 {
			watch(main+0x428, 6)
		}
	}
	for _, start := range []int{c + 4, c + 0x20} {
		if !loaded {
			guard(start, 24)
		}
		n := 6
		if loaded {
			n = int(r[start+24])
			if n > 6 {
				continue
			}
		}
		for i := 0; i < n; i++ {
			a := battleOffset(r, start+4*i, 0x140)
			if a < 0 {
				continue
			}
			if loaded {
				guard(a, 4)
				if pk := battleOffset(r, a, 136); pk >= 0 {
					watch(pk, 136)
				}
			}
			watch(a, 0x140)
		}
	}
}

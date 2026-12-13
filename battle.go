package main

// Native battle decoder retained for the previously supported 1.0.10 layout.
type BattleMove struct {
	ID    int `json:"id"`
	PP    int `json:"pp"`
	MaxPP int `json:"maxPp"`
}
type BattleMon struct {
	Species int          `json:"species"`
	Level   int          `json:"level"`
	HP      int          `json:"hp"`
	MaxHP   int          `json:"maxHp"`
	Ability int          `json:"ability"`
	Stats   [5]int       `json:"stats"`
	Stages  [7]int       `json:"stages"`
	Moves   []BattleMove `json:"moves"`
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

package main

// BattleMove represents a single move slot and its live PP inside a Gen 5 / BB2 BattleMon.
type BattleMove struct {
	ID    int `json:"id"`
	PP    int `json:"pp"`
	MaxPP int `json:"maxPp"`
}

// BattleMon represents an active or benched Pokémon inside the live BB2 battle engine.
type BattleMon struct {
	Species int          `json:"species"`
	Level   int          `json:"level"`
	HP      int          `json:"hp"`
	MaxHP   int          `json:"maxHp"`
	Status  string       `json:"status,omitempty"`
	Ability int          `json:"ability"`
	Stats   [5]int       `json:"stats"`  // Atk, Def, SpA, SpD, Spe
	Stages  [7]int       `json:"stages"` // Atk, Def, SpA, SpD, Spe, Acc, Eva (-6..+6)
	Moves   []BattleMove `json:"moves"`
}

// BattleSide represents side-specific conditions (screens, hazards, tailwind).
type BattleSide struct {
	Reflect     int  `json:"reflect,omitempty"`
	LightScreen int  `json:"lightScreen,omitempty"`
	AuroraVeil  int  `json:"auroraVeil,omitempty"`
	Tailwind    int  `json:"tailwind,omitempty"`
	StealthRock bool `json:"stealthRock,omitempty"`
	Spikes      int  `json:"spikes,omitempty"`
	ToxicSpikes int  `json:"toxicSpikes,omitempty"`
}

// BattleField represents global field conditions (weather, terrain, rooms).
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

// BattleState represents the live in-battle state decoded from DS main RAM.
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
	sp := u16(r, o+0x0c)
	maxHP := u16(r, o+0x0e)
	hp := u16(r, o+0x10)
	ability := u16(r, o+0x16)
	lvl := int(r[o+0x18])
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
			moves = append(moves, BattleMove{
				ID:    id,
				PP:    int(r[mo+2]),
				MaxPP: int(r[mo+3]),
			})
		}
	}
	// Gen 5 BattleMon major status condition slots (4-byte entries starting at +0x24):
	// 0=par, 1=slp, 2=frz, 3=brn, 4=psn (bit 7 = toxic)
	status := ""
	switch {
	case u32(r, o+0x24) != 0:
		status = "par"
	case u32(r, o+0x28) != 0:
		status = "slp"
	case u32(r, o+0x2c) != 0:
		status = "frz"
	case u32(r, o+0x30) != 0:
		status = "brn"
	case u32(r, o+0x34) != 0:
		if r[o+0x34]&0x80 != 0 {
			status = "tox"
		} else {
			status = "psn"
		}
	}
	return BattleMon{
		Species: sp,
		Level:   lvl,
		HP:      hp,
		MaxHP:   maxHP,
		Status:  status,
		Ability: ability,
		Stats:   stats,
		Stages:  stages,
		Moves:   moves,
	}, true
}

// decodeBattle extracts live in-battle state from a 4MB BB2 v1.0.10 RAM snapshot.
// Returns nil when not currently in battle.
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

	// Static overlay pointer verified across 5 live BB2 v1.0.10 battle dumps:
	//   0x021dd880 -> BtlPokeContainer (+0x04 = player slots, +0x20 = opponent slots)
	container := readPtr(0x021dd880)
	if container == 0 {
		return nil
	}

	var pParty, oParty []BattleMon
	for i := 0; i < 6; i++ {
		if p := readPtr(container + 0x04 + i*4); p != 0 {
			if bm, ok := decodeBattleMon(r, p); ok {
				pParty = append(pParty, bm)
			}
		}
	}
	for i := 0; i < 6; i++ {
		if p := readPtr(container + 0x20 + i*4); p != 0 {
			if bm, ok := decodeBattleMon(r, p); ok {
				oParty = append(oParty, bm)
			}
		}
	}
	if len(pParty) == 0 || len(oParty) == 0 {
		return nil
	}

	w := int(r[0x021dd8e8-dsBase])
	wt := int(r[0x021dd8ec-dsBase])
	wNames := map[int]string{1: "Sun", 2: "Rain", 3: "Snow", 4: "Sand"}
	wName := wNames[w]
	if wName == "" {
		w = 0
		wt = 0
	} else if wt == 255 {
		wt = 0
	}
	trAct := r[0x021dda34-dsBase] != 0
	trTurns := int(r[0x021dd934-dsBase])
	if !trAct {
		trTurns = 0
	} else if trTurns == 0 {
		trTurns = 1
	}

	return &BattleState{
		Active: true,
		Field: BattleField{
			Weather:      w,
			WeatherName:  wName,
			WeatherTurns: wt,
			TrickRoom:    trTurns,
		},
		Player:        &pParty[0],
		Opponent:      &oParty[0],
		PlayerParty:   pParty,
		OpponentParty: oParty,
	}
}

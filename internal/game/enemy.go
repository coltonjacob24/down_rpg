package game

import "github.com/coltonjacob24/down_rpg/internal/game/world"

type EnemyType int

const (
	EnemyCavecrawler EnemyType = iota
	EnemyAbyssal
	EnemyBrawn
	EnemyStalker
	EnemyBoss
)

type Enemy struct {
	Type     EnemyType
	Name     string
	Position world.Position
}

func (e Enemy) Icon() string {
	switch e.Type {
	case EnemyCavecrawler:
		return CavecrawlerSymbol
	case EnemyAbyssal:
		return AbyssalSymbol
	case EnemyBrawn:
		return BrawnSymbol
	case EnemyStalker:
		return StalkerSymbol
	case EnemyBoss:
		return BossSymbol
	default:
		return "?"
	}
}

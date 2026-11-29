package analyser

import (
	"context"
	"io"

	demoinfocs "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
)

type Analyser struct {
	parser *demoinfocs.Parser

	mapName string

	rounds        []*Round
	currentRound  *Round
	previousRound *Round
	roundsPlayed  int

	roundStarted bool
	matchEnded   bool

	//Current ScoreBoard scores
	ctScore int
	tScore  int

	//Convars -----------------
	maxRounds         int
	overtimeMaxRounds int
	freeArmor         int

	//Demo participants
	spectators map[uint64]string
	players    map[string](map[uint64]string)

	isSimpleReader bool
}

func NewAnalyser(demostream io.Reader, isSimpleReader bool) *Analyser {
	analyser := &Analyser{}

	parser := demoinfocs.NewParser(demostream)
	analyser.parser = parser
	analyser.isSimpleReader = isSimpleReader

	return analyser
}

// Used to gather information about RoundStart..End and team scores
func (analyser *Analyser) FirstParse() {
	analyser.setDefault()

	analyser.registerNetMessageHandlers()
	analyser.registerMatchEventHandlers()

	// Parse to end
	err := analyser.parser.ParseToEnd(context.Background())
	if err != demoinfocs.ErrUnexpectedEndOfDemo {
		analyser.printEndOfParsing()
	}

	analyser.printMap()
	if !analyser.isSimpleReader {
		analyser.printRoundsPlayed()
	}
	analyser.printPlayers()
	analyser.printSpectators()
}

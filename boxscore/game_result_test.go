package boxscore

import "testing"

func TestHasGameResult(t *testing.T) {
	if HasGameResult(BoxscoreEnvelope{}) {
		t.Fatal("empty envelope reported as played")
	}

	preview := BoxscoreEnvelope{Data: BoxscoreData{
		Scorebox: &Scorebox{Teams: []ScoreboxTeam{
			{Name: &LinkContent{Content: "Miami Dolphins"}},
			{Name: &LinkContent{Content: "Las Vegas Raiders"}},
		}},
	}}
	if HasGameResult(preview) {
		t.Fatal("scoreless preview reported as played")
	}

	withLinescore := preview
	withLinescore.Data.Linescore = &Linescore{}
	if !HasGameResult(withLinescore) {
		t.Fatal("preview with linescore not recognized as played")
	}

	withScore := preview
	withScore.Data.Scorebox.Teams[0].Score = 14
	if !HasGameResult(withScore) {
		t.Fatal("game with points not recognized as played")
	}
}

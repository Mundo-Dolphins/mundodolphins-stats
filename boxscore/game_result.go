package boxscore

// HasGameResult distinguishes scoreless previews from games with a result.
func HasGameResult(env BoxscoreEnvelope) bool {
	if env.Data.Scorebox == nil || len(env.Data.Scorebox.Teams) < 2 {
		return false
	}
	return env.Data.Linescore != nil || env.Data.Scorebox.Teams[0].Score != 0 || env.Data.Scorebox.Teams[1].Score != 0
}

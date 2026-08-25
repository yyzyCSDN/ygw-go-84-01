package opening

import "gatehoist/internal/model"

func shouldAccept(history []model.OpeningSample, at int64) bool {
	if len(history) == 0 {
		return true
	}
	return at > history[len(history)-1].At
}

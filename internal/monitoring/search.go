package monitoring

import (
	"strings"
)

func (p *ProcStatistic) SearchProcess(name string) ProcStatistic {
	var resP ProcStatistic
	name = strings.ToLower(name)

	for _, tP := range p.prcses {
		if strings.Contains(strings.ToLower(tP.Name), name) {
			resP.prcses = append(resP.prcses, tP)
		}
	}
	return resP
}

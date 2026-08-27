package reel

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// 两台卷取机有红不应亮完成：fanout 未全部到位时，不得写"全线到位"假象。
		return false, fmt.Errorf("%s fanout incomplete: %w", "paperreel", first)
	}
	return true, nil
}

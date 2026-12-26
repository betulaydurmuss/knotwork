package vm

import "github.com/betulaydurmuss/knotwork/internal/prog"

// All finds the matches in a text one after the other, at most most of
// them. The steps of all runs together are limited.
func All(p *prog.Prog, text []rune, most, limit int) (found []Result, steps int, err error) {
	if limit <= 0 {
		limit = Limit
	}
	for at := 0; at <= len(text) && len(found) < most; {
		if steps >= limit {
			return found, steps, ErrLimit
		}
		res, err := Match(p, text, at, Options{Limit: limit - steps})
		steps += res.Steps
		if err != nil {
			return found, steps, err
		}
		if res.Groups == nil {
			break
		}
		found = append(found, res)
		if at = res.Groups[1]; at == res.Groups[0] {
			at++ // an empty match must not be found again
		}
	}
	return found, steps, nil
}

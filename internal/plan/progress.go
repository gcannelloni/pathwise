package plan

// Progress summarises a path.
type Progress struct {
	Done      int
	Skipped   int
	Total     int
	HoursLeft int
	Next      *Step // first step still to do; nil when the path is finished
}

// Percent is the share of steps that no longer need work, from 0 to 100.
func (p Progress) Percent() int {
	if p.Total == 0 {
		return 0
	}
	return (p.Done + p.Skipped) * 100 / p.Total
}

// Finished reports whether a non-empty path has no step left to do.
func (p Progress) Finished() bool {
	return p.Total > 0 && p.Next == nil
}

// Summarize counts progress and finds the next step.
func Summarize(steps []Step) Progress {
	p := Progress{Total: len(steps)}
	for i, st := range steps {
		switch st.Status {
		case Done:
			p.Done++
		case Skipped:
			p.Skipped++
		default:
			p.HoursLeft += st.Hours
			if p.Next == nil {
				p.Next = &steps[i]
			}
		}
	}
	return p
}

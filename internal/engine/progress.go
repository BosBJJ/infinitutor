package engine

// The Progress page: how far a student has come, and what's next.

import (
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/store"
)

// Progress is everything the Progress page shows for a profile.
type Progress struct {
	Name             string          `json:"name"`
	Score            int             `json:"score"`
	Mastered         int             `json:"mastered"`
	Total            int             `json:"total"`
	Assessments      []ResultSummary `json:"assessments"`
	MasteryOverTime  []DayCount      `json:"masteryOverTime"`  // topics mastered at the end of each day, from the first mastery to today
	Activity         []DayActivity   `json:"activity"`         // practice answers on each of the last activityDays days, oldest first
	DayStreak        int             `json:"dayStreak"`        // days in a row with practice, ending today (or yesterday)
	BestDayStreak    int             `json:"bestDayStreak"`    // the longest such run in the saved history
	Attempts         int             `json:"attempts"`         // practice answers in the saved history
	CorrectPct       int             `json:"correctPct"`       // share of those that were right
	MasteredThisWeek int             `json:"masteredThisWeek"` // topics mastered in the last 7 days
	Areas            []AreaProgress  `json:"areas"`
	Classes          []ClassProgress `json:"classes"`
	RecentlyMastered []MasteredTopic `json:"recentlyMastered"` // newest first
	Milestones       []Milestone     `json:"milestones"`       // the next goals worth aiming at
}

// DayCount is a number for one day, such as topics mastered by then.
type DayCount struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int    `json:"count"`
}

// DayActivity is one day's practice.
type DayActivity struct {
	Date     string `json:"date"`
	Answered int    `json:"answered"`
	Correct  int    `json:"correct"`
}

// AreaProgress is one area's mastered count.
type AreaProgress struct {
	Name     string `json:"name"`
	Color    string `json:"color"`
	Mastered int    `json:"mastered"`
	Total    int    `json:"total"`
}

// ClassProgress is how ready a student is for one class.
type ClassProgress struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Mastered int    `json:"mastered"`
	Total    int    `json:"total"`
}

// MasteredTopic is a topic in the "recently mastered" list.
type MasteredTopic struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	AreaColor  string    `json:"areaColor"`
	MasteredAt time.Time `json:"masteredAt"`
	MasteredBy string    `json:"masteredBy"`
}

// Milestone is a goal with how much is left, such as "3 topics to reach 50".
type Milestone struct {
	Label    string `json:"label"`
	Done     int    `json:"done"`
	Goal     int    `json:"goal"`
	Unit     string `json:"unit"`     // what Done and Goal count, such as "topics"
	Kind     string `json:"kind"`     // score | class | streak
	ClassID  string `json:"classId"`  // for a class milestone
	Achieved bool   `json:"achieved"` // already reached (shown as a trophy)
}

const activityDays = 35 // five weeks, shown as a 7 × 5 grid

// dayKey is the calendar day of t in local time, as YYYY-MM-DD.
func dayKey(t time.Time) string { return t.Local().Format("2006-01-02") }

// SummarizeProgress builds a profile's Progress page.
func SummarizeProgress(u *store.User, now time.Time) Progress {
	p := Progress{Name: u.Name, Total: len(catalog.Topics), Assessments: Summaries(u)}

	// mastery: by area, by class, recent, and over time
	mastered := map[string]bool{}
	var masteredDates []time.Time
	for _, a := range catalog.Areas {
		ap := AreaProgress{Name: a.Name, Color: a.Color}
		for _, t := range catalog.Topics {
			if t.Area != a.ID {
				continue
			}
			ap.Total++
			ts := u.Topic(t.ID)
			if !ts.Mastered {
				continue
			}
			ap.Mastered++
			mastered[t.ID] = true
			p.RecentlyMastered = append(p.RecentlyMastered, MasteredTopic{ID: t.ID, Name: t.Name, AreaColor: a.Color, MasteredAt: ts.MasteredAt, MasteredBy: ts.MasteredBy})
			if !ts.MasteredAt.IsZero() {
				masteredDates = append(masteredDates, ts.MasteredAt)
				if now.Sub(ts.MasteredAt) < 7*24*time.Hour {
					p.MasteredThisWeek++
				}
			}
		}
		p.Mastered += ap.Mastered
		p.Areas = append(p.Areas, ap)
	}
	p.Score = int(math.Round(100 * float64(p.Mastered) / float64(p.Total)))
	sort.SliceStable(p.RecentlyMastered, func(i, j int) bool { return p.RecentlyMastered[i].MasteredAt.After(p.RecentlyMastered[j].MasteredAt) })
	if len(p.RecentlyMastered) > 8 {
		p.RecentlyMastered = p.RecentlyMastered[:8]
	}
	if p.RecentlyMastered == nil {
		p.RecentlyMastered = []MasteredTopic{}
	}
	p.MasteryOverTime = masteryOverTime(masteredDates, now)
	for _, c := range catalog.Courses {
		cp := ClassProgress{ID: c.ID, Name: c.Name, Total: len(c.Topics)}
		for _, id := range c.Topics {
			if mastered[id] {
				cp.Mastered++
			}
		}
		p.Classes = append(p.Classes, cp)
	}

	// practice: activity grid, streaks, accuracy
	perDay := map[string]*DayActivity{}
	correct := 0
	for _, e := range u.History {
		p.Attempts++
		k := dayKey(e.Time)
		d := perDay[k]
		if d == nil {
			d = &DayActivity{Date: k}
			perDay[k] = d
		}
		d.Answered++
		if e.Correct {
			d.Correct++
			correct++
		}
	}
	if p.Attempts > 0 {
		p.CorrectPct = int(math.Round(100 * float64(correct) / float64(p.Attempts)))
	}
	for i := activityDays - 1; i >= 0; i-- {
		k := dayKey(now.AddDate(0, 0, -i))
		if d := perDay[k]; d != nil {
			p.Activity = append(p.Activity, *d)
		} else {
			p.Activity = append(p.Activity, DayActivity{Date: k})
		}
	}
	p.DayStreak, p.BestDayStreak = dayStreaks(perDay, now)
	p.Milestones = nextMilestones(p)
	return p
}

// masteryOverTime counts, for each day from the first mastery to today, how
// many of the currently mastered topics had been mastered by the end of it.
func masteryOverTime(dates []time.Time, now time.Time) []DayCount {
	if len(dates) == 0 {
		return []DayCount{}
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	var out []DayCount
	i := 0
	for day := dates[0].Local(); dayKey(day) <= dayKey(now); day = day.AddDate(0, 0, 1) {
		k := dayKey(day)
		for i < len(dates) && dayKey(dates[i]) <= k {
			i++
		}
		out = append(out, DayCount{Date: k, Count: i})
		if len(out) > 400 { // a year and a bit is plenty for the chart
			out = out[len(out)-400:]
		}
	}
	return out
}

// dayStreaks returns the run of practice days ending today (or yesterday, so
// the streak isn't "lost" before today's practice) and the longest run.
func dayStreaks(perDay map[string]*DayActivity, now time.Time) (current, best int) {
	var days []string
	for k := range perDay {
		days = append(days, k)
	}
	sort.Strings(days)
	run := 0
	var prev time.Time
	for _, k := range days {
		d, _ := time.ParseInLocation("2006-01-02", k, time.Local)
		if run > 0 && dayKey(prev.AddDate(0, 0, 1)) == k {
			run++
		} else {
			run = 1
		}
		prev = d
		best = max(best, run)
	}
	today, yesterday := dayKey(now), dayKey(now.AddDate(0, 0, -1))
	if len(days) > 0 && (days[len(days)-1] == today || days[len(days)-1] == yesterday) {
		current = run
	}
	return current, best
}

// nextMilestones picks goals that are close enough to motivate: the next
// score mark, the class furthest along, and the next streak length.
func nextMilestones(p Progress) []Milestone {
	var out []Milestone
	for _, mark := range []int{25, 50, 75, 100} {
		need := int(math.Ceil(float64(mark) * float64(p.Total) / 100))
		if p.Mastered < need {
			out = append(out, Milestone{Label: "Reach a mastery score of " + strconv.Itoa(mark), Done: p.Mastered, Goal: need, Unit: "topics", Kind: "score"})
			break
		}
	}
	// the unfinished class with the largest share already mastered (ties go
	// to the one earlier in the sequence), so the goal builds on what's done
	best := -1
	share := func(c ClassProgress) float64 { return float64(c.Mastered) / float64(c.Total) }
	for i, c := range p.Classes {
		if c.Mastered < c.Total && (best < 0 || share(c) > share(p.Classes[best])) {
			best = i
		}
	}
	if best >= 0 {
		c := p.Classes[best]
		out = append(out, Milestone{Label: "Be ready for " + c.Name, Done: c.Mastered, Goal: c.Total, Unit: "topics", Kind: "class", ClassID: c.ID})
	}
	for _, c := range p.Classes {
		if c.Mastered == c.Total && c.Total > 0 {
			out = append(out, Milestone{Label: "Ready for " + c.Name, Done: c.Total, Goal: c.Total, Unit: "topics", Kind: "class", ClassID: c.ID, Achieved: true})
		}
	}
	for _, goal := range []int{3, 7, 14, 30, 60, 100} {
		if p.DayStreak < goal {
			out = append(out, Milestone{Label: "Practice " + strconv.Itoa(goal) + " days in a row", Done: p.DayStreak, Goal: goal, Unit: "days", Kind: "streak"})
			break
		}
	}
	return out
}

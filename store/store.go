package store

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Frequency int

const (
	Daily Frequency = iota
	Weekly
	Monthly
	Custom
)

func (f Frequency) String() string {
	switch f {
	case Daily:
		return "Daily"
	case Weekly:
		return "Weekly"
	case Monthly:
		return "Monthly"
	case Custom:
		return "Custom"
	default:
		return "unknown"
	}
}

type Habit struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Description  *string    `json:"description,omitempty"`
	StartDate    time.Time `json:"start_date"`
	Frequency    Frequency `json:"frequency"`
	IntervalDays int       `json:"interval_days"`
	LastDone     *time.Time `json:"last_done,omitempty"`
	Streak       int       `json:"streak"`
	TargetCount  *int       `json:"target_count,omitempty"`
	CurrentCount int       `json:"current_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type HabitStore struct {
	Habits []Habit `json:"habits"`
	NextID int `json:"next_id"`
}

func NewHabitStore() *HabitStore {
	return &HabitStore{
		Habits: []Habit{},
		NextID: 1,
	}
}

func NewHabit(
	name string,
	frequency Frequency,
	intervalDays int,
	targetCount *int,
	description ...string,) *Habit {
	now := time.Now()
	habit := &Habit{
		Name: name,
		StartDate: now,
		Frequency: frequency,
		IntervalDays: intervalDays,
		TargetCount: targetCount,
		LastDone: nil,
		Streak: 0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if len(description) > 0 && description[0] != "" {
		habit.Description = &description[0]
	}

	return habit
}

// Load from JSON file
func Load(path string) (*HabitStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return NewHabitStore(), nil
	}

	var store HabitStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}

	return &store, nil
}

// Save to JSON file
func (s *HabitStore) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (s *HabitStore) FindHabitByID(id int) (*Habit, int) {
	for i := range s.Habits {
		if s.Habits[i].ID == id {
			return &s.Habits[i], i
		}
	}
	return nil, -1
}

func (s *HabitStore) FindHabitByName(name string) (*Habit, int) {
	name = strings.TrimSpace(strings.ToLower(name))

	for i := range s.Habits {
		if strings.ToLower(s.Habits[i].Name) == name {
			return &s.Habits[i], i
		}
	}
	return nil, -1
}


func (s *HabitStore) ResolveHabitRef(ref string) (*Habit, int, error) {
	// Try ID first
	if id, err := strconv.Atoi(ref); err == nil {
		if h, idx := s.FindHabitByID(id); h != nil {
			return h, idx, nil
		}
	}

	// Treat as name
	if h, idx := s.FindHabitByName(ref); h != nil {
		return h, idx, nil
	}

	return nil, -1, errors.New("habit not found")
}



// AddHabit adds a new habit into store
func (s *HabitStore) AddHabit(
	name string,
	frequency Frequency,
	intervalDays int,
	targetCount *int,
	desc ...string) *Habit {
	habit := NewHabit(name, frequency, intervalDays, targetCount, desc...)
	habit.ID = s.NextID
	s.Habits = append(s.Habits, *habit)
	s.NextID++

	return habit
}

func (s *HabitStore) ListHabits() []Habit {
	return s.Habits
}

func (s *HabitStore) MarkDone(ref string) error {
	h, _, err := s.ResolveHabitRef(ref)
	if err != nil {
		return err
	}

	now := time.Now()

	if h.LastDone != nil {
		diff := now.Sub(*h.LastDone).Hours() / 24
		switch h.Frequency {
		case Daily:
			if diff < 2 {
				h.Streak++
			} else {
				h.Streak = 1
			}
		case Weekly:
			if diff <= 7 {
				h.Streak++
			} else {
				h.Streak = 1
			}
		case Custom:
			if diff <= float64(h.IntervalDays*2) {
				h.Streak++
			} else {
				h.Streak = 1
			}
		default:
			panic("unhandled default case")
		}
	} else {
		h.Streak = 1
	}

	h.LastDone = &now
	h.UpdatedAt = now

	if h.TargetCount != nil {
		h.CurrentCount++
	}

	return nil
}

func (s *HabitStore) DeleteHabit(ref string) error {
	_, idx, err := s.ResolveHabitRef(ref)
	if err != nil {
		return err
	}

	s.Habits = append(s.Habits[:idx], s.Habits[idx+1:]...)
	return nil
}

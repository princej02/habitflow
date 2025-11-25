# 🧘‍♂️ HabitFlow — A Minimalistic CLI Habit Tracker

HabitFlow is a lightweight, distraction-free CLI habit tracker built in Go.
It lets you create, track, complete, and delete habits directly from your terminal — no cloud, no accounts, no UI noise.

It's designed to be simple, fast, and local-first.

---

## 🚀 Features

- Create habits with optional descriptions
- Support for daily, weekly, and custom intervals
- Track streaks and last completion time
- Mark habits as done (by **ID or name**)
- Delete habits by id or name
- JSON file persistence (future-ready for SQLite)
- Clean, simple Cobra-based CLI
- Works fully offline

---

## 📦 Installation (Local Dev)

### **Clone the repo**
```bash
git clone https://github.com/princej02/habitflow
go run .
go build -o habitflow
./habitflow
```

## 🛠 CLI Commands

### Add a habit
```
habitflow add "Read"
habitflow add "Gym" --description "Strength training"
habitflow add "Play elden ring" -f daily -d "Kill a boss each day"
```
### List habits
```
habitflow list
```
### Mark a habit as done
```
habitflow done 3
habitflow done --name "Read"
```
### Delete a habit
```
habitflow delete 2
habitflow delete --name "Read"
```
## 📚 What I Learned

This project was created to practice:
- Designing a small CLI using Cobra
- Building structs and managing states
- working with frequencies, streaks, and habit logic
- using go modules and simple project structure
- using local files to load and save data.

## 🔮 Future Improvements (Optional)

These are things I might add later, but they’re not required:

- SQLite or Postgres persistence via GORM
- Export/import habits
- Streak calculations on app startup
- Progress reports (weekly/monthly summaries)
- API mode (turn CLI into a server)

## License
![License](https://img.shields.io/badge/license-MIT-blue)
![Status](https://img.shields.io/badge/status-learning_project-orange)

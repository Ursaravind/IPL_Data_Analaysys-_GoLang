# IPL Analysis in GoLang
This project analyzes Indian Premier League (IPL) data using Go. 
## 📂 Project Structure
```

├── data
│   ├── deliveries.csv
│   ├── matches.csv
│   └── umpires.csv
├── go.mod
├── go.sum
├── plots
│   └── matches_by_team_season.png
├── README.md
└── src
    ├── analysis
    │   ├── 01_total_runs.go
    │   ├── 02_top_batsman_rcb.go
    │   ├── 03_foreign_umpire.go
    │   ├── 04_matches_by_team_by_season.go
    │   ├── barplot.go
    │   └── csv_loader.go
    ├── main.go
    └── plots
        ├── foreign_umpires.png
        ├── matches_by_team_season.png.png
        ├── rcb_batsmen.png
        └── team_runs.png
```

## 🚀 Features

- **Reusable CSV loaders** (`LoadMatches`, `LoadDeliveries`, `LoadUmpires`)
- **Bar plots** for top batsmen, foreign umpire analysis
- **Grouped plots** for matches by team per season
- **Custom colors and legends** for IPL franchises

---

## 🛠️ Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/aravindkumar/Ipl-Golang.git
   cd Ipl-Golang
    ```
## Install dependencies:
```
go get github.com/gocarina/gocsv
go get gonum.org/v1/plot/...
```  
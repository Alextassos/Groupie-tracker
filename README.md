# Groupie Tracker - Filters & Search

A dynamic web application built with **Golang** that fetches data from a RESTful API and provides advanced filtering and searching capabilities for music artists and bands.

## 🚀 Features

- **Advanced Search Bar**: Real-time suggestions (Autocomplete) for:
  - Artist/Band names
  - Members
  - Locations
  - First Album dates
  - Creation dates
- **Multi-Filter System**:
  - **Creation Year**: Range slider to filter bands by their founding year.
  - **First Album Year**: Range slider to filter by the release date of the first album.
  - **Number of Members**: Checkbox filters to select bands based on their member count.
  - **Location Filter**: Search for bands that performed in specific cities or countries.
- **Responsive Design**: A modern, 3D-styled UI with glassmorphism effects and smooth transitions.
- **Optimized Performance**: Backend data fetching using **Goroutines** for concurrent API calls.

## 🛠️ Tech Stack

- **Backend**: Go (Golang)
- **Frontend**: HTML5, CSS3 (Advanced 3D Effects), JavaScript (Native)
- **API**: [Groupie Trackers API](https://herokuapp.com)

## 📋 Prerequisites

- [Go](https://golang.org) (version 1.16 or higher recommended)

## 🔧 Installation & Running

1. **Clone the repository**:
   ```bash
   git clone <your-repository-link>
   cd groupie-tracker-filters
   ```

2. **Run the server**:
   ```bash
   go run main.go
   ```

3. **Open your browser**:
   Navigate to `http://localhost:8080`

## 🔍 How to Use

1. **Search**: Start typing in the search bar to see live suggestions. The search is case-insensitive.
2. **Apply Filters**: Adjust the range sliders for years or check the number of members you are looking for.
3. **Explore**: Click on any artist card to see detailed information, including concert locations and dates in a 3D interactive layout.

## 📝 Authors

* **Alex Tassos** - [GitHub Profile](https://github.com)
* **Konstantinos Diamantis** - [GitHub Profile](https://github.com)

## ⚖️ License
This project was developed as part of the Zone01 coding curriculum.

package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Activity struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Location       string    `json:"location"`
	StartTime      string    `json:"start_time"`
	EndTime        string    `json:"end_time"`
	MaxParticipants int      `json:"max_participants"`
	Deadline       string    `json:"deadline"`
	NeedApproval   bool      `json:"need_approval"`
	Fee            int       `json:"fee"`
	Status         string    `json:"status"`
	CreatedAt      string    `json:"created_at"`
	CheckinCode    string    `json:"checkin_code"`
}

type Registration struct {
	ID            int    `json:"id"`
	ActivityID    int    `json:"activity_id"`
	UserName      string `json:"user_name"`
	Phone         string `json:"phone"`
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
	IsWaitlist    bool   `json:"is_waitlist"`
	WaitlistOrder int    `json:"waitlist_order"`
	CheckedIn     bool   `json:"checked_in"`
	CreatedAt     string `json:"created_at"`
}

type Review struct {
	ID          int    `json:"id"`
	ActivityID  int    `json:"activity_id"`
	UserName    string `json:"user_name"`
	Rating      int    `json:"rating"`
	Comment     string `json:"comment"`
	CreatedAt   string `json:"created_at"`
}

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./community.db")
	if err != nil {
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		location TEXT,
		start_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		max_participants INTEGER NOT NULL,
		deadline DATETIME NOT NULL,
		need_approval BOOLEAN DEFAULT 0,
		fee INTEGER DEFAULT 0,
		status TEXT DEFAULT 'active',
		checkin_code TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS registrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		activity_id INTEGER NOT NULL,
		user_name TEXT NOT NULL,
		phone TEXT,
		status TEXT DEFAULT 'pending',
		payment_status TEXT DEFAULT 'unpaid',
		is_waitlist BOOLEAN DEFAULT 0,
		waitlist_order INTEGER DEFAULT 0,
		checked_in BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (activity_id) REFERENCES activities(id)
	);

	CREATE TABLE IF NOT EXISTS reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		activity_id INTEGER NOT NULL,
		user_name TEXT NOT NULL,
		rating INTEGER NOT NULL,
		comment TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (activity_id) REFERENCES activities(id)
	);`

	_, err = db.Exec(createTableSQL)
	return err
}

func generateRandomCode(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[num.Int64()]
	}
	return string(b)
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func getActivities(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, title, description, location, start_time, end_time, 
		max_participants, deadline, need_approval, fee, status, checkin_code, created_at 
		FROM activities ORDER BY created_at DESC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var activities []Activity
	for rows.Next() {
		var a Activity
		err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.Location, &a.StartTime, &a.EndTime,
			&a.MaxParticipants, &a.Deadline, &a.NeedApproval, &a.Fee, &a.Status, &a.CheckinCode, &a.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		activities = append(activities, a)
	}
	jsonResponse(w, activities, http.StatusOK)
}

func createActivity(w http.ResponseWriter, r *http.Request) {
	var a Activity
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := db.Exec(`INSERT INTO activities 
		(title, description, location, start_time, end_time, max_participants, deadline, need_approval, fee, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active')`,
		a.Title, a.Description, a.Location, a.StartTime, a.EndTime, a.MaxParticipants, a.Deadline, a.NeedApproval, a.Fee)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	a.ID = int(id)
	jsonResponse(w, a, http.StatusCreated)
}

func getActivity(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/activities/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid activity ID", http.StatusBadRequest)
		return
	}

	var a Activity
	err = db.QueryRow(`SELECT id, title, description, location, start_time, end_time, 
		max_participants, deadline, need_approval, fee, status, checkin_code, created_at 
		FROM activities WHERE id = ?`, id).Scan(
		&a.ID, &a.Title, &a.Description, &a.Location, &a.StartTime, &a.EndTime,
		&a.MaxParticipants, &a.Deadline, &a.NeedApproval, &a.Fee, &a.Status, &a.CheckinCode, &a.CreatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "Activity not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, a, http.StatusOK)
}

func cancelActivity(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/activities/")
	idStr = strings.TrimSuffix(idStr, "/cancel")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid activity ID", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec("UPDATE activities SET status = 'cancelled' WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("UPDATE registrations SET payment_status = '待退费' WHERE activity_id = ? AND payment_status = 'paid'", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tx.Commit()
	jsonResponse(w, map[string]string{"message": "Activity cancelled successfully"}, http.StatusOK)
}

func generateCheckinCode(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/activities/")
	idStr = strings.TrimSuffix(idStr, "/checkin-code")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid activity ID", http.StatusBadRequest)
		return
	}

	code := generateRandomCode(6)
	_, err = db.Exec("UPDATE activities SET checkin_code = ? WHERE id = ?", code, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"code": code}, http.StatusOK)
}

func getRegistrations(w http.ResponseWriter, r *http.Request) {
	activityID := r.URL.Query().Get("activity_id")
	query := `SELECT id, activity_id, user_name, phone, status, payment_status, 
		is_waitlist, waitlist_order, checked_in, created_at FROM registrations`
	args := []interface{}{}

	if activityID != "" {
		query += " WHERE activity_id = ?"
		args = append(args, activityID)
	}
	query += " ORDER BY created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var registrations []Registration
	for rows.Next() {
		var reg Registration
		err := rows.Scan(&reg.ID, &reg.ActivityID, &reg.UserName, &reg.Phone, &reg.Status,
			&reg.PaymentStatus, &reg.IsWaitlist, &reg.WaitlistOrder, &reg.CheckedIn, &reg.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		registrations = append(registrations, reg)
	}
	jsonResponse(w, registrations, http.StatusOK)
}

func getConfirmedCount(activityID int) (int, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM registrations 
		WHERE activity_id = ? AND status = 'confirmed' AND is_waitlist = 0`, activityID).Scan(&count)
	return count, err
}

func createRegistration(w http.ResponseWriter, r *http.Request) {
	var reg Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var activity Activity
	err := db.QueryRow(`SELECT id, max_participants, need_approval, deadline, status, fee 
		FROM activities WHERE id = ?`, reg.ActivityID).Scan(
		&activity.ID, &activity.MaxParticipants, &activity.NeedApproval, &activity.Deadline, &activity.Status, &activity.Fee)
	if err == sql.ErrNoRows {
		http.Error(w, "Activity not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if activity.Status != "active" {
		http.Error(w, "Activity is not active", http.StatusBadRequest)
		return
	}

	confirmedCount, err := getConfirmedCount(reg.ActivityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	isWaitlist := false
	waitlistOrder := 0
	status := "pending"

	if !activity.NeedApproval {
		if confirmedCount >= activity.MaxParticipants {
			isWaitlist = true
			var maxOrder int
			db.QueryRow(`SELECT COALESCE(MAX(waitlist_order), 0) FROM registrations 
				WHERE activity_id = ? AND is_waitlist = 1`, reg.ActivityID).Scan(&maxOrder)
			waitlistOrder = maxOrder + 1
			status = "confirmed"
		} else {
			status = "confirmed"
		}
	}

	paymentStatus := "unpaid"
	if activity.Fee == 0 {
		paymentStatus = "paid"
	}

	result, err := db.Exec(`INSERT INTO registrations 
		(activity_id, user_name, phone, status, payment_status, is_waitlist, waitlist_order)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		reg.ActivityID, reg.UserName, reg.Phone, status, paymentStatus, isWaitlist, waitlistOrder)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	reg.ID = int(id)
	reg.Status = status
	reg.PaymentStatus = paymentStatus
	reg.IsWaitlist = isWaitlist
	reg.WaitlistOrder = waitlistOrder

	jsonResponse(w, reg, http.StatusCreated)
}

func approveRegistration(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/registrations/")
	idStr = strings.TrimSuffix(idStr, "/approve")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid registration ID", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var activityID int
	err = tx.QueryRow("SELECT activity_id FROM registrations WHERE id = ?", id).Scan(&activityID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var maxParticipants, confirmedCount int
	err = tx.QueryRow(`SELECT a.max_participants, COUNT(r.id) 
		FROM activities a LEFT JOIN registrations r ON a.id = r.activity_id 
		AND r.status = 'confirmed' AND r.is_waitlist = 0 WHERE a.id = ? GROUP BY a.id`, activityID).Scan(
		&maxParticipants, &confirmedCount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	isWaitlist := false
	if confirmedCount >= maxParticipants {
		isWaitlist = true
		var maxOrder int
		tx.QueryRow(`SELECT COALESCE(MAX(waitlist_order), 0) FROM registrations 
			WHERE activity_id = ? AND is_waitlist = 1`, activityID).Scan(&maxOrder)
		_, err = tx.Exec(`UPDATE registrations SET status = 'confirmed', is_waitlist = 1, waitlist_order = ? WHERE id = ?`,
			maxOrder+1, id)
	} else {
		_, err = tx.Exec(`UPDATE registrations SET status = 'confirmed', is_waitlist = 0 WHERE id = ?`, id)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tx.Commit()
	jsonResponse(w, map[string]interface{}{"message": "Registration approved", "is_waitlist": isWaitlist}, http.StatusOK)
}

func rejectRegistration(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/registrations/")
	idStr = strings.TrimSuffix(idStr, "/reject")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid registration ID", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var activityID, waitlistOrder int
	var isWaitlist bool
	err = tx.QueryRow("SELECT activity_id, is_waitlist, waitlist_order FROM registrations WHERE id = ?", id).Scan(
		&activityID, &isWaitlist, &waitlistOrder)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = tx.Exec("UPDATE registrations SET status = 'rejected' WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if isWaitlist {
		_, err = tx.Exec(`UPDATE registrations SET waitlist_order = waitlist_order - 1 
			WHERE activity_id = ? AND is_waitlist = 1 AND waitlist_order > ?`, activityID, waitlistOrder)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	tx.Commit()
	jsonResponse(w, map[string]string{"message": "Registration rejected"}, http.StatusOK)
}

func checkin(w http.ResponseWriter, r *http.Request) {
	var data struct {
		ActivityID int    `json:"activity_id"`
		UserName   string `json:"user_name"`
		Code       string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var correctCode string
	var startTimeStr string
	err := db.QueryRow("SELECT checkin_code, start_time FROM activities WHERE id = ?", data.ActivityID).Scan(&correctCode, &startTimeStr)
	if err != nil {
		http.Error(w, "Activity not found", http.StatusNotFound)
		return
	}

	startTimeStr = strings.TrimSuffix(startTimeStr, "Z")
	startTime, err := time.ParseInLocation("2006-01-02T15:04:05", startTimeStr, time.Local)
	if err != nil {
		startTime, _ = time.ParseInLocation(time.RFC3339, startTimeStr, time.Local)
	}

	now := time.Now()
	windowStart := startTime.Add(-1 * time.Hour)
	windowEnd := startTime.Add(3 * time.Hour)

	if now.Before(windowStart) || now.After(windowEnd) {
		http.Error(w, "不在签到时间范围内", http.StatusBadRequest)
		return
	}

	if correctCode == "" || correctCode != data.Code {
		http.Error(w, "Invalid check-in code", http.StatusBadRequest)
		return
	}

	result, err := db.Exec(`UPDATE registrations SET checked_in = 1 
		WHERE activity_id = ? AND user_name = ? AND status = 'confirmed'`,
		data.ActivityID, data.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Registration not found or not confirmed", http.StatusNotFound)
		return
	}

	jsonResponse(w, map[string]string{"message": "Check-in successful"}, http.StatusOK)
}

func updatePayment(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/registrations/")
	idStr = strings.TrimSuffix(idStr, "/payment")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid registration ID", http.StatusBadRequest)
		return
	}

	var data struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE registrations SET payment_status = ? WHERE id = ?", data.Status, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "Payment status updated"}, http.StatusOK)
}

func getReviews(w http.ResponseWriter, r *http.Request) {
	activityID := r.URL.Query().Get("activity_id")
	query := `SELECT id, activity_id, user_name, rating, comment, created_at FROM reviews`
	args := []interface{}{}

	if activityID != "" {
		query += " WHERE activity_id = ?"
		args = append(args, activityID)
	}
	query += " ORDER BY created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var reviews []Review
	for rows.Next() {
		var rev Review
		err := rows.Scan(&rev.ID, &rev.ActivityID, &rev.UserName, &rev.Rating, &rev.Comment, &rev.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		reviews = append(reviews, rev)
	}
	jsonResponse(w, reviews, http.StatusOK)
}

func createReview(w http.ResponseWriter, r *http.Request) {
	var rev Review
	if err := json.NewDecoder(r.Body).Decode(&rev); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var exists bool
	db.QueryRow(`SELECT EXISTS(SELECT 1 FROM registrations 
		WHERE activity_id = ? AND user_name = ? AND status = 'confirmed' AND checked_in = 1)`,
		rev.ActivityID, rev.UserName).Scan(&exists)
	if !exists {
		http.Error(w, "Only checked-in participants can review this activity", http.StatusBadRequest)
		return
	}

	result, err := db.Exec(`INSERT INTO reviews (activity_id, user_name, rating, comment)
		VALUES (?, ?, ?, ?)`, rev.ActivityID, rev.UserName, rev.Rating, rev.Comment)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	rev.ID = int(id)
	jsonResponse(w, rev, http.StatusCreated)
}

func getReviewSummary(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/activities/")
	idStr = strings.TrimSuffix(idStr, "/review-summary")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid activity ID", http.StatusBadRequest)
		return
	}

	var count int
	var avgRating float64
	err = db.QueryRow(`SELECT COUNT(*), COALESCE(AVG(rating), 0) FROM reviews WHERE activity_id = ?`, id).Scan(&count, &avgRating)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{
		"review_count": count,
		"average_rating": fmt.Sprintf("%.1f", avgRating),
	}, http.StatusOK)
}

func promoteWaitlist(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/activities/")
	idStr = strings.TrimSuffix(idStr, "/promote-waitlist")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid activity ID", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var maxParticipants, confirmedCount int
	err = tx.QueryRow(`SELECT max_participants FROM activities WHERE id = ?`, id).Scan(&maxParticipants)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = tx.QueryRow(`SELECT COUNT(*) FROM registrations WHERE activity_id = ? AND status = 'confirmed' AND is_waitlist = 0`, id).Scan(&confirmedCount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	promoted := 0
	for confirmedCount < maxParticipants {
		result, err := tx.Exec(`
			UPDATE registrations 
			SET is_waitlist = 0, waitlist_order = 0 
			WHERE id = (
				SELECT id FROM registrations 
				WHERE activity_id = ? AND is_waitlist = 1 AND status = 'confirmed' 
				ORDER BY waitlist_order ASC LIMIT 1
			)`, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			break
		}

		_, err = tx.Exec(`UPDATE registrations SET waitlist_order = waitlist_order - 1 
			WHERE activity_id = ? AND is_waitlist = 1`, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		confirmedCount++
		promoted++
	}

	tx.Commit()
	jsonResponse(w, map[string]int{"promoted": promoted}, http.StatusOK)
}

func main() {
	if err := initDB(); err != nil {
		fmt.Println("Failed to initialize database:", err)
		return
	}
	defer db.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
			return
		}
		fs.ServeHTTP(w, r)
	})

	http.HandleFunc("/api/activities", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getActivities(w, r)
		} else if r.Method == "POST" {
			createActivity(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/activities/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/cancel") && r.Method == "POST" {
			cancelActivity(w, r)
		} else if strings.HasSuffix(path, "/checkin-code") && r.Method == "POST" {
			generateCheckinCode(w, r)
		} else if strings.HasSuffix(path, "/review-summary") && r.Method == "GET" {
			getReviewSummary(w, r)
		} else if strings.HasSuffix(path, "/promote-waitlist") && r.Method == "POST" {
			promoteWaitlist(w, r)
		} else if r.Method == "GET" {
			getActivity(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/registrations", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getRegistrations(w, r)
		} else if r.Method == "POST" {
			createRegistration(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/registrations/", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/approve") && r.Method == "POST" {
			approveRegistration(w, r)
		} else if strings.HasSuffix(path, "/reject") && r.Method == "POST" {
			rejectRegistration(w, r)
		} else if strings.HasSuffix(path, "/payment") && r.Method == "PUT" {
			updatePayment(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/checkin", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			checkin(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/api/reviews", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getReviews(w, r)
		} else if r.Method == "POST" {
			createReview(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	fmt.Println("Server starting on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

type FilmItem struct {
	JudulFilm    string `json:"judul_film"`
	InfoTambahan string `json:"info_tambahan"`
}

type PageData struct {
	Mode        string
	UserEmail   string
	UserName    string
	UserID      string
	ErrorMsg    string
	SuccessMsg  string
	SearchQuery string
	LastSQL     string
	LatencyMs   string
	Films       []FilmItem
	FilmCount   int
	HasSearched bool
}

type APIResponse struct {
	Status     string     `json:"status"`
	Message    string     `json:"message"`
	UserID     string     `json:"user_id,omitempty"`
	UserEmail  string     `json:"user_email,omitempty"`
	Data       []FilmItem `json:"data,omitempty"`
	QueryShown string     `json:"query_shown,omitempty"`
	LatencyMs  float64    `json:"latency_ms"`
}

var loginHTML string = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Bioskop VVI - Portal Member (Testbed PoC)</title>
<style>
  body { font-family: 'Segoe UI', system-ui, sans-serif; background: #0f172a; color: #e2e8f0; margin: 0; padding: 24px; display: flex; justify-content: center; align-items: center; min-height: 100vh; }
  .card { background: #1e293b; border: 1px solid #334155; border-radius: 12px; width: 100%; max-width: 520px; padding: 28px; box-shadow: 0 20px 25px -5px rgba(0,0,0,0.4); }
  .mode-bar { display: flex; justify-content: space-between; align-items: center; padding: 10px 14px; border-radius: 8px; margin-bottom: 20px; font-size: 13px; font-weight: 600; }
  .mode-vuln { background: rgba(220, 38, 38, 0.18); border: 1px solid #ef4444; color: #fca5a5; }
  .mode-safe { background: rgba(22, 163, 74, 0.18); border: 1px solid #22c55e; color: #86efac; }
  .btn-switch { background: #334155; color: #f8fafc; border: 1px solid #475569; padding: 6px 12px; border-radius: 6px; cursor: pointer; text-decoration: none; font-size: 12px; }
  .btn-switch:hover { background: #475569; }
  h1 { margin: 0 0 6px 0; font-size: 22px; color: #f8fafc; }
  p.sub { margin: 0 0 20px 0; font-size: 13px; color: #94a3b8; }
  label { display: block; font-size: 13px; margin-bottom: 6px; color: #cbd5e1; }
  input[type="text"], input[type="password"] { width: 100%; box-sizing: border-box; padding: 10px 12px; border-radius: 8px; border: 1px solid #475569; background: #0f172a; color: #f8fafc; margin-bottom: 14px; font-family: monospace; font-size: 14px; }
  button.submit { width: 100%; padding: 11px; border: none; border-radius: 8px; background: #2563eb; color: white; font-weight: 600; font-size: 14px; cursor: pointer; }
  button.submit:hover { background: #1d4ed8; }
  .alert-err { background: rgba(220, 38, 38, 0.2); border: 1px solid #ef4444; color: #fecaca; padding: 10px 12px; border-radius: 8px; font-size: 13px; margin-bottom: 16px; word-break: break-word; }
  .inspector { margin-top: 20px; background: #020617; border: 1px solid #334155; border-radius: 8px; padding: 12px; font-size: 12px; }
  .inspector-title { color: #38bdf8; font-weight: 600; margin-bottom: 6px; display: flex; justify-content: space-between; }
  code { font-family: 'Consolas', monospace; color: #facc15; word-break: break-all; display: block; line-height: 1.45; }
</style>
</head>
<body>
<div class="card">
  {{if eq .Mode "safe"}}
  <div class="mode-bar mode-safe">
    <span>MODE: SECURE (Prepared Statement)</span>
    <a class="btn-switch" href="/set-mode?mode=vuln&next=/login">Ganti ke Vulnerable</a>
  </div>
  {{else}}
  <div class="mode-bar mode-vuln">
    <span>MODE: VULNERABLE (String Concat)</span>
    <a class="btn-switch" href="/set-mode?mode=safe&next=/login">Ganti ke Secure</a>
  </div>
  {{end}}

  <h1>Bioskop VVI - Login Member</h1>
  <p class="sub">Testbed Lokal FORESTY Lab (127.0.0.1) | Database: bioskop_vvi</p>

  {{if .ErrorMsg}}
  <div class="alert-err">{{.ErrorMsg}}</div>
  {{end}}

  <form method="POST" action="/login">
    <label for="email">Email / Payload Injeksi</label>
    <input type="text" id="email" name="email" placeholder="contoh: dewi.m@email.com atau ' OR '1'='1 -- " required>
    <label for="password">Kata Sandi</label>
    <input type="password" id="password" name="password" placeholder="Masukkan kata sandi">
    <button type="submit" class="submit">Masuk ke Dashboard</button>
  </form>

  {{if .LastSQL}}
  <div class="inspector">
    <div class="inspector-title">
      <span>Query Inspector (Backend Go)</span>
      <span>Latensi: {{.LatencyMs}} ms</span>
    </div>
    <code>{{.LastSQL}}</code>
  </div>
  {{end}}
</div>
</body>
</html>`

var dashboardHTML string = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Dashboard Member - Bioskop VVI</title>
<style>
  body { font-family: 'Segoe UI', system-ui, sans-serif; background: #0f172a; color: #e2e8f0; margin: 0; padding: 24px; display: flex; justify-content: center; }
  .container { width: 100%; max-width: 860px; }
  .card { background: #1e293b; border: 1px solid #334155; border-radius: 12px; padding: 24px; margin-bottom: 20px; }
  .mode-bar { display: flex; justify-content: space-between; align-items: center; padding: 10px 14px; border-radius: 8px; margin-bottom: 18px; font-size: 13px; font-weight: 600; }
  .mode-vuln { background: rgba(220, 38, 38, 0.18); border: 1px solid #ef4444; color: #fca5a5; }
  .mode-safe { background: rgba(22, 163, 74, 0.18); border: 1px solid #22c55e; color: #86efac; }
  .btn-switch { background: #334155; color: #f8fafc; border: 1px solid #475569; padding: 6px 12px; border-radius: 6px; cursor: pointer; text-decoration: none; font-size: 12px; margin-left: 8px; }
  .header-row { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 12px; border-bottom: 1px solid #334155; padding-bottom: 14px; margin-bottom: 18px; }
  .badge { background: #0f172a; border: 1px solid #475569; padding: 6px 12px; border-radius: 6px; font-size: 13px; color: #38bdf8; font-family: monospace; }
  .search-form { display: flex; gap: 10px; margin-bottom: 16px; }
  input[type="text"] { flex: 1; padding: 10px 12px; border-radius: 8px; border: 1px solid #475569; background: #0f172a; color: #f8fafc; font-family: monospace; font-size: 14px; }
  button.search-btn { padding: 10px 18px; border: none; border-radius: 8px; background: #2563eb; color: white; font-weight: 600; cursor: pointer; }
  table { width: 100%; border-collapse: collapse; margin-top: 12px; font-size: 14px; }
  th, td { text-align: left; padding: 10px 12px; border-bottom: 1px solid #334155; }
  th { background: #0f172a; color: #94a3b8; font-size: 12px; text-transform: uppercase; }
  .alert-err { background: rgba(220, 38, 38, 0.2); border: 1px solid #ef4444; color: #fecaca; padding: 10px 12px; border-radius: 8px; font-size: 13px; margin-bottom: 14px; word-break: break-word; }
  .inspector { background: #020617; border: 1px solid #334155; border-radius: 8px; padding: 12px; font-size: 12px; margin-top: 16px; }
  .inspector-title { color: #38bdf8; font-weight: 600; margin-bottom: 6px; display: flex; justify-content: space-between; }
  code { font-family: 'Consolas', monospace; color: #facc15; word-break: break-all; display: block; line-height: 1.45; }
</style>
</head>
<body>
<div class="container">
  <div class="card">
    {{if eq .Mode "safe"}}
    <div class="mode-bar mode-safe">
      <span>MODE: SECURE (Prepared Statement)</span>
      <div>
        <a class="btn-switch" href="/set-mode?mode=vuln&next=/dashboard">Ganti ke Vulnerable</a>
        <a class="btn-switch" href="/logout">Logout</a>
      </div>
    </div>
    {{else}}
    <div class="mode-bar mode-vuln">
      <span>MODE: VULNERABLE (String Concat)</span>
      <div>
        <a class="btn-switch" href="/set-mode?mode=safe&next=/dashboard">Ganti ke Secure</a>
        <a class="btn-switch" href="/logout">Logout</a>
      </div>
    </div>
    {{end}}

    <div class="header-row">
      <div>
        <h2 style="margin:0 0 4px 0;">Riwayat & Pencarian Tiket Film Member</h2>
        <span style="font-size:13px; color:#94a3b8;">Relasi: table_member &rarr; pembelian &rarr; tiket &rarr; jadwal_tayang &rarr; film</span>
      </div>
      <div class="badge">{{.UserID}} | {{.UserName}} ({{.UserEmail}})</div>
    </div>

    <form class="search-form" method="GET" action="/dashboard">
      <input type="text" name="q" value="{{.SearchQuery}}" placeholder="Cari judul film milikmu (atau uji payload UNION SELECT)...">
      <button type="submit" class="search-btn">Cari Film</button>
    </form>

    {{if .ErrorMsg}}
    <div class="alert-err">{{.ErrorMsg}}</div>
    {{end}}

    <table>
      <thead>
        <tr>
          <th style="width:45%;">Judul Film / Kolom 1</th>
          <th style="width:55%;">Detail Tiket & Transaksi / Kolom 2</th>
        </tr>
      </thead>
      <tbody>
        {{range .Films}}
        <tr>
          <td>{{.JudulFilm}}</td>
          <td>{{.InfoTambahan}}</td>
        </tr>
        {{else}}
        <tr>
          <td colspan="2" style="color:#94a3b8; text-align:center;">Tidak ada riwayat tiket film ditemukan untuk sesi/pencarian ini.</td>
        </tr>
        {{end}}
      </tbody>
    </table>

    {{if .LastSQL}}
    <div class="inspector">
      <div class="inspector-title">
        <span>Query Inspector (Backend Go)</span>
        <span>Latensi: {{.LatencyMs}} ms</span>
      </div>
      <code>{{.LastSQL}}</code>
    </div>
    {{end}}
  </div>
</div>
</body>
</html>`

func getActiveMode(r *http.Request) string {
	var qMode string = r.URL.Query().Get("mode")
	if qMode == "safe" || qMode == "vuln" {
		return qMode
	}
	var c *http.Cookie
	var err error
	c, err = r.Cookie("query_mode")
	if err == nil && (c.Value == "safe" || c.Value == "vuln") {
		return c.Value
	}
	return "vuln"
}

func setModeHandler(w http.ResponseWriter, r *http.Request) {
	var mode string = r.URL.Query().Get("mode")
	if mode != "safe" && mode != "vuln" {
		mode = "vuln"
	}
	var nextPath string = r.URL.Query().Get("next")
	if nextPath == "" {
		nextPath = "/login"
	}
	http.SetCookie(w, &http.Cookie{
		Name:  "query_mode",
		Value: mode,
		Path:  "/",
	})
	http.Redirect(w, r, nextPath, http.StatusSeeOther)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session_uid", Value: "", Path: "/", MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: "session_email", Value: "", Path: "/", MaxAge: -1})
	http.SetCookie(w, &http.Cookie{Name: "session_name", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func executeLogin(mode string, email string, password string) (string, string, string, string, float64, error) {
	var start time.Time = time.Now()
	var uid string
	var mailOut string
	var nameOut string
	var shownQuery string
	var err error

	if mode == "safe" {
		var sqlText string = "SELECT id_member, nama_member, email FROM table_member WHERE email = ? AND kata_sandi = ? LIMIT 1"
		shownQuery = fmt.Sprintf("%s  [params: %q, %q]", sqlText, email, password)
		err = db.QueryRow(sqlText, email, password).Scan(&uid, &nameOut, &mailOut)
	} else {
		var rawQuery string = fmt.Sprintf(
			"SELECT id_member, nama_member, email FROM table_member WHERE email = '%s' AND kata_sandi = '%s' LIMIT 1",
			email, password,
		)
		shownQuery = rawQuery
		err = db.QueryRow(rawQuery).Scan(&uid, &nameOut, &mailOut)
	}

	var elapsedMs float64 = float64(time.Since(start).Microseconds()) / 1000.0
	return uid, nameOut, mailOut, shownQuery, elapsedMs, err
}

func executeMemberFilmSearch(mode string, memberID string, keyword string) ([]FilmItem, string, float64, error) {
	var start time.Time = time.Now()
	var shownQuery string
	var rows *sql.Rows
	var err error

	var baseSelect string = "SELECT f.judul_film, CONCAT(t.id_tiket, ' | ', j.tanggal_tayang, ' (', j.format_film, ') | ', p.status_pembayaran) FROM tiket t JOIN pembelian p ON t.id_pembelian = p.id_pembelian JOIN jadwal_tayang j ON t.id_jadwal = j.id_jadwal JOIN film f ON j.id_film = f.id_film"

	if mode == "safe" {
		var sqlText string = baseSelect + " WHERE p.id_member = ? AND f.judul_film LIKE ?"
		var pattern string = "%" + keyword + "%"
		shownQuery = fmt.Sprintf("%s  [params: %q, %q]", sqlText, memberID, pattern)
		rows, err = db.Query(sqlText, memberID, pattern)
	} else {
		var rawQuery string = fmt.Sprintf(
			"%s WHERE p.id_member = '%s' AND f.judul_film LIKE '%%%s%%'",
			baseSelect, memberID, keyword,
		)
		shownQuery = rawQuery
		rows, err = db.Query(rawQuery)
	}

	var elapsedMs float64 = float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return nil, shownQuery, elapsedMs, err
	}
	defer rows.Close()

	var buffer [256]FilmItem
	var count int = 0
	for rows.Next() && count < 256 {
		var col1 string
		var col2 string
		if scanErr := rows.Scan(&col1, &col2); scanErr == nil {
			buffer[count] = FilmItem{JudulFilm: col1, InfoTambahan: col2}
			count = count + 1
		}
	}

	return buffer[:count], shownQuery, elapsedMs, nil
}

func loginPageHandler(w http.ResponseWriter, r *http.Request) {
	var mode string = getActiveMode(r)
	var tmpl *template.Template = template.Must(template.New("login").Parse(loginHTML))

	if r.Method == http.MethodGet {
		tmpl.Execute(w, PageData{Mode: mode})
		return
	}

	r.ParseForm()
	var email string = r.FormValue("email")
	var password string = r.FormValue("password")

	var uid string
	var nameOut string
	var mailOut string
	var shownQuery string
	var elapsedMs float64
	var err error
	uid, nameOut, mailOut, shownQuery, elapsedMs, err = executeLogin(mode, email, password)

	if err == sql.ErrNoRows {
		tmpl.Execute(w, PageData{
			Mode:      mode,
			ErrorMsg:  "Login gagal: email atau kata sandi tidak cocok.",
			LastSQL:   shownQuery,
			LatencyMs: fmt.Sprintf("%.2f", elapsedMs),
		})
		return
	} else if err != nil {
		tmpl.Execute(w, PageData{
			Mode:      mode,
			ErrorMsg:  "SQL Error: " + err.Error(),
			LastSQL:   shownQuery,
			LatencyMs: fmt.Sprintf("%.2f", elapsedMs),
		})
		return
	}

	http.SetCookie(w, &http.Cookie{Name: "session_uid", Value: uid, Path: "/"})
	http.SetCookie(w, &http.Cookie{Name: "session_name", Value: nameOut, Path: "/"})
	http.SetCookie(w, &http.Cookie{Name: "session_email", Value: mailOut, Path: "/"})
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func dashboardPageHandler(w http.ResponseWriter, r *http.Request) {
	var uidCookie *http.Cookie
	var emailCookie *http.Cookie
	var nameCookie *http.Cookie
	var err1 error
	var err2 error
	uidCookie, err1 = r.Cookie("session_uid")
	emailCookie, err2 = r.Cookie("session_email")
	if err1 != nil || err2 != nil || uidCookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	var userName string = "Member"
	var err3 error
	nameCookie, err3 = r.Cookie("session_name")
	if err3 == nil && nameCookie.Value != "" {
		userName = nameCookie.Value
	}

	var mode string = getActiveMode(r)
	var keyword string = r.URL.Query().Get("q")
	var films []FilmItem
	var shownQuery string
	var elapsedMs float64
	var err error
	films, shownQuery, elapsedMs, err = executeMemberFilmSearch(mode, uidCookie.Value, keyword)

	var tmpl *template.Template = template.Must(template.New("dash").Parse(dashboardHTML))
	var data PageData = PageData{
		Mode:        mode,
		UserID:      uidCookie.Value,
		UserName:    userName,
		UserEmail:   emailCookie.Value,
		SearchQuery: keyword,
		LastSQL:     shownQuery,
		LatencyMs:   fmt.Sprintf("%.2f", elapsedMs),
		Films:       films,
	}
	if err != nil {
		data.ErrorMsg = "SQL Error: " + err.Error()
	}
	tmpl.Execute(w, data)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func apiLoginHandler(w http.ResponseWriter, r *http.Request) {
	var mode string = getActiveMode(r)
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{Status: "error", Message: "invalid json"})
		return
	}

	var uid string
	var mailOut string
	var shownQuery string
	var elapsedMs float64
	var err error
	uid, _, mailOut, shownQuery, elapsedMs, err = executeLogin(mode, req.Email, req.Password)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusUnauthorized, APIResponse{
			Status: "fail", Message: "Kredensial tidak cocok", QueryShown: shownQuery, LatencyMs: elapsedMs,
		})
		return
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status: "sql_error", Message: err.Error(), QueryShown: shownQuery, LatencyMs: elapsedMs,
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Status: "success", Message: "Login berhasil", UserID: uid, UserEmail: mailOut, QueryShown: shownQuery, LatencyMs: elapsedMs,
	})
}

func apiSearchHandler(w http.ResponseWriter, r *http.Request) {
	var mode string = getActiveMode(r)
	var memberID string = r.URL.Query().Get("member_id")
	if strings.TrimSpace(memberID) == "" {
		memberID = "MBR0004"
	}
	var keyword string = r.URL.Query().Get("q")

	var films []FilmItem
	var shownQuery string
	var elapsedMs float64
	var err error
	films, shownQuery, elapsedMs, err = executeMemberFilmSearch(mode, memberID, keyword)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status: "sql_error", Message: err.Error(), QueryShown: shownQuery, LatencyMs: elapsedMs,
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Status: "success", Message: "Query selesai", Data: films, QueryShown: shownQuery, LatencyMs: elapsedMs,
	})
}

func main() {
	var dsn string = "root:Mehtar2006$@tcp(127.0.0.1:3306)/bioskop_vvi?parseTime=true"
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatalf("Gagal terhubung ke MariaDB lokal: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	http.HandleFunc("/set-mode", setModeHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/login", loginPageHandler)
	http.HandleFunc("/dashboard", dashboardPageHandler)
	http.HandleFunc("/api/login", apiLoginHandler)
	http.HandleFunc("/api/search", apiSearchHandler)

	fmt.Println("Server PoC Bioskop VVI berjalan terisolasi di http://127.0.0.1:8080/login")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}

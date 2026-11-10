package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"latihan-fiber/app/model"
	"latihan-fiber/config"
	"latihan-fiber/database"
	"latihan-fiber/helper"
)

func fire(n int, job func(i int) string) map[string]int {
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	results := make(chan string, n) 

	for i := 0; i < n; i++ {
		ready.Add(1)
		done.Add(1)
		go func(i int) {
			defer done.Done()
			ready.Done() 
			<-start
			results <- job(i)
		}(i)
	}
	ready.Wait()
	close(start) 
	done.Wait()  
	close(results)

	tally := map[string]int{}
	for r := range results {
		tally[r]++
	}
	return tally
}

type tester struct {
	base   string
	pool   *pgxpool.Pool
	client *http.Client
	users  []model.User 
	tokens []string     
}

func main() {
	mode := flag.String("mode", "crowd", "crowd | credits | swap | check | helpful")
	base := flag.String("base", "http://localhost:3000", "alamat dasar server (tanpa /api/v1)")
	doReset := flag.Bool("reset", true, "reset database sebelum uji (sama dengan scripts/reset.sql)")
	flag.Parse()

	config.LoadEnv()
	ctx := context.Background()

	pool, err := database.NewPool(ctx)
	if err != nil {
		fatal("gagal terhubung ke database:", err)
	}
	defer pool.Close()

	t := &tester{
		base: strings.TrimRight(*base, "/") + "/api/v1",
		pool: pool,
		client: &http.Client{
			Timeout: 20 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        256,
				MaxIdleConnsPerHost: 256,
			},
		},
	}

	if *mode == "check" {
		os.Exit(t.check(ctx))
	}

	if err := t.loadUsers(ctx); err != nil {
		fatal("gagal menyiapkan akun uji:", err)
	}
	if *doReset {
		if err := t.reset(ctx); err != nil {
			fatal("gagal reset:", err)
		}
	}

	ok := false
	switch *mode {
	case "crowd":
		ok = t.crowd(ctx)
	case "credits":
		ok = t.credits(ctx)
	case "swap":
		ok = t.swap(ctx)
	case "helpful":
		ok = t.helpful(ctx)
	default:
		fatal("mode tidak dikenal:", *mode)
	}
	if !ok {
		os.Exit(1)
	}
}

func fatal(args ...any) {
	fmt.Fprintln(os.Stderr, args...)
	os.Exit(2)
}

// ---------------------------------------------------------------- persiapan
func (t *tester) loadUsers(ctx context.Context) error {
	rows, err := t.pool.Query(ctx,
		`SELECT id, username, role FROM users
		 WHERE username ~ '^mhs[0-9]{3}$' ORDER BY username`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			return err
		}
		t.users = append(t.users, u)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(t.users) < 60 {
		return fmt.Errorf("butuh 60 akun mhsNNN, baru ada %d — jalankan migrations/006_seed_loadtest.sql", len(t.users))
	}

	secret := config.GetEnv("JWT_SECRET", "")
	if len(secret) < 32 {
		return fmt.Errorf("JWT_SECRET kosong atau terlalu pendek (harus sama dengan milik server)")
	}
	jwtManager := helper.NewJWTManager(
		secret,
		config.GetEnv("JWT_ISSUER", "praktikum-backend"),
		time.Duration(config.GetEnvInt("JWT_ACCESS_TTL_MINUTES", 15))*time.Minute,
	)
	for _, u := range t.users {
		token, err := jwtManager.GenerateAccess(u)
		if err != nil {
			return err
		}
		t.tokens = append(t.tokens, token)
	}
	return nil
}

func (t *tester) reset(ctx context.Context) error {
	if _, err := t.pool.Exec(ctx,
		`DELETE FROM enrollments
		 WHERE user_id IN (SELECT id FROM users WHERE username LIKE 'mhs%')`); err != nil {
		return err
	}
	return t.recount(ctx)
}

func (t *tester) recount(ctx context.Context) error {
	_, err := t.pool.Exec(ctx,
		`UPDATE courses c
		 SET enrolled_count = (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id)`)
	return err
}

func (t *tester) courseID(ctx context.Context, code string) (int, error) {
	var id int
	err := t.pool.QueryRow(ctx, "SELECT id FROM courses WHERE code = $1", code).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("kelas %s tidak ditemukan: %w", code, err)
	}
	return id, nil
}

// ---------------------------------------------------------------- HTTP
func (t *tester) call(method, path, token string, body any) string {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, t.base+path, reader)
	if err != nil {
		return "ERR request"
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return "ERR jaringan/timeout"
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 400 {
		return fmt.Sprintf("%d OK", resp.StatusCode)
	}
	var e struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(data, &e)
	if e.Code == "" {
		e.Code = "(tanpa code)"
	}
	return fmt.Sprintf("%d %s", resp.StatusCode, e.Code)
}

func printTally(tally map[string]int) {
	keys := make([]string, 0, len(tally))
	for k := range tally {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("hasil request:")
	for _, k := range keys {
		fmt.Printf("%-28s %d\n", k, tally[k])
	}
}

// ---------------------------------------------------------------- konsistensi

type courseState struct {
	Code       string
	Quota      int
	Counter    int
	Rows       int
	Consistent bool
}

func (t *tester) courseStates(ctx context.Context, codes ...string) ([]courseState, error) {
	rows, err := t.pool.Query(ctx,
		`SELECT c.code, c.quota, c.enrolled_count,
		        (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id)
		 FROM courses c WHERE c.code = ANY($1) ORDER BY c.code`, codes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []courseState
	for rows.Next() {
		var s courseState
		if err := rows.Scan(&s.Code, &s.Quota, &s.Counter, &s.Rows); err != nil {
			return nil, err
		}
		s.Consistent = s.Counter == s.Rows && s.Rows <= s.Quota
		out = append(out, s)
	}
	return out, rows.Err()
}

func printCourseStates(states []courseState) bool {
	all := true
	for _, s := range states {
		verdict := "KONSISTEN"
		if !s.Consistent {
			verdict = "TIDAK KONSISTEN"
			all = false
		}
		fmt.Printf("%s kuota=%d enrolled_count=%d baris enrollments=%d -> %s\n",
			s.Code, s.Quota, s.Counter, s.Rows, verdict)
	}
	return all
}

func (t *tester) allCountersMatch(ctx context.Context) (bool, error) {
	var bad int
	err := t.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM courses c
		 WHERE c.enrolled_count <> (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id)`).Scan(&bad)
	return bad == 0, err
}

func (t *tester) deadlocks(ctx context.Context) int {
	var n int
	err := t.pool.QueryRow(ctx,
		"SELECT deadlocks FROM pg_stat_database WHERE datname = current_database()").Scan(&n)
	if err != nil {
		return -1
	}
	return n
}

// ---------------------------------------------------------------- C.1

func (t *tester) crowd(ctx context.Context) bool {
	id, err := t.courseID(ctx, "IF399")
	if err != nil {
		fatal(err)
	}
	fmt.Println("60 mahasiswa berebut kelas IF399 secara serentak...")

	startAt := time.Now()
	tally := fire(60, func(i int) string {
		return t.call(http.MethodPost, "/courses/"+strconv.Itoa(id)+"/enroll", t.tokens[i], nil)
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	states, err := t.courseStates(ctx, "IF399")
	if err != nil {
		fatal(err)
	}
	return printCourseStates(states)
}

// ---------------------------------------------------------------- C.2

func (t *tester) credits(ctx context.Context) bool {
	codes := []string{"IF101", "IF102"}
	for i := 301; i <= 310; i++ {
		codes = append(codes, "IF"+strconv.Itoa(i))
	}
	ids := make([]int, len(codes))
	for i, code := range codes {
		id, err := t.courseID(ctx, code)
		if err != nil {
			fatal(err)
		}
		ids[i] = id
	}
	const attackers = 10
	fmt.Printf("%d mahasiswa, masing-masing mendaftar ke %d kelas 3 SKS secara serentak (batas %d SKS)...\n",
		attackers, len(codes), 24)

	startAt := time.Now()
	tally := fire(attackers*len(codes), func(i int) string {
		student := i / len(codes)
		course := ids[i%len(codes)]
		return t.call(http.MethodPost, "/courses/"+strconv.Itoa(course)+"/enroll", t.tokens[student], nil)
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	rows, err := t.pool.Query(ctx,
		`SELECT u.username, COALESCE(SUM(c.credits), 0)
		 FROM users u
		 LEFT JOIN enrollments e ON e.user_id = u.id
		 LEFT JOIN courses c ON c.id = e.course_id
		 WHERE u.username = ANY($1)
		 GROUP BY u.username ORDER BY u.username`, studentNames(attackers))
	if err != nil {
		fatal(err)
	}
	defer rows.Close()
	ok := true
	for rows.Next() {
		var name string
		var total int
		if err := rows.Scan(&name, &total); err != nil {
			fatal(err)
		}
		if total > 24 {
			fmt.Printf("%s mengambil %d SKS (> 24) -> MELANGGAR BATAS\n", name, total)
			ok = false
		}
	}
	if err := rows.Err(); err != nil {
		fatal(err)
	}
	if ok {
		fmt.Printf("seluruh %d mahasiswa <= 24 SKS -> KONSISTEN\n", attackers)
	} else {
		fmt.Println("-> TIDAK KONSISTEN")
	}

	match, err := t.allCountersMatch(ctx)
	if err != nil {
		fatal(err)
	}
	if match {
		fmt.Println("enrolled_count seluruh kelas = jumlah baris enrollments -> KONSISTEN")
	} else {
		fmt.Println("enrolled_count ada yang tidak sama dengan jumlah baris enrollments -> TIDAK KONSISTEN")
		ok = false
	}
	return ok
}

func studentNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("mhs%03d", i+1)
	}
	return names
}

// ---------------------------------------------------------------- C.3

func (t *tester) swap(ctx context.Context) bool {
	id101, err := t.courseID(ctx, "IF101")
	if err != nil {
		fatal(err)
	}
	id102, err := t.courseID(ctx, "IF102")
	if err != nil {
		fatal(err)
	}

	const pairs = 20
	for i := 0; i < pairs*2; i++ {
		course := id101
		if i >= pairs {
			course = id102
		}
		if _, err := t.pool.Exec(ctx,
			"INSERT INTO enrollments (course_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
			course, t.users[i].ID); err != nil {
			fatal("persiapan swap gagal:", err)
		}
	}
	if err := t.recount(ctx); err != nil {
		fatal(err)
	}

	fmt.Printf("%d pasang mahasiswa pindah kelas berlawanan arah secara serentak...\n", pairs)
	before := t.deadlocks(ctx)

	startAt := time.Now()
	tally := fire(pairs*2, func(i int) string {
		from, to := id101, id102
		if i >= pairs {
			from, to = id102, id101
		}
		return t.call(http.MethodPost, "/enrollments/swap", t.tokens[i],
			map[string]int{"from_course_id": from, "to_course_id": to})
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	time.Sleep(1500 * time.Millisecond)
	after := t.deadlocks(ctx)
	deadlocks := "tidak diketahui"
	if before >= 0 && after >= 0 {
		deadlocks = strconv.Itoa(after - before)
	}
	fmt.Printf("deadlock terdeteksi PostgreSQL selama uji: %s\n", deadlocks)

	states, err := t.courseStates(ctx, "IF101", "IF102")
	if err != nil {
		fatal(err)
	}
	return printCourseStates(states)
}

// ---------------------------------------------------------------- C.5

func (t *tester) check(ctx context.Context) int {
	start := time.Now()
	resp, err := t.client.Get(t.base + "/health")
	if err != nil {
		fmt.Println("health: TIDAK DAPAT DIHUBUNGI:", err)
		return 1
	}
	_ = resp.Body.Close()
	fmt.Printf("health: %d %.6fs\n", resp.StatusCode, time.Since(start).Seconds())

	rows, err := t.pool.Query(ctx,
		`SELECT pid, state,
		        COALESCE(EXTRACT(EPOCH FROM (now() - xact_start)), 0)::float8 AS lama_detik,
		        COALESCE(left(query, 60), '')
		 FROM pg_stat_activity
		 WHERE datname = current_database() AND state <> 'idle' AND pid <> pg_backend_pid()`)
	if err != nil {
		fmt.Println("gagal membaca pg_stat_activity:", err)
		return 2
	}
	defer rows.Close()
	idleInTx := 0
	fmt.Println("koneksi aplikasi yang tidak menganggur:")
	for rows.Next() {
		var pid int
		var state, query string
		var lama float64
		if err := rows.Scan(&pid, &state, &lama, &query); err != nil {
			fmt.Println("gagal membaca baris:", err)
			return 2
		}
		fmt.Printf("  pid=%d state=%s lama=%.3fs query=%q\n", pid, state, lama, query)
		if strings.HasPrefix(state, "idle in transaction") {
			idleInTx++
		}
	}
	if err := rows.Err(); err != nil {
		fmt.Println("gagal membaca hasil:", err)
		return 2
	}
	fmt.Printf("koneksi 'idle in transaction': %d\n", idleInTx)
	if resp.StatusCode != http.StatusOK || idleInTx > 0 {
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- Modul 10
func (t *tester) callJSON(method, path, token string, body any) (int, []byte) {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, t.base+path, reader)
	if err != nil {
		return 0, nil
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return 0, nil
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func (t *tester) helpfulCount(reviewID, token string) (int, bool) {
	status, data := t.callJSON(http.MethodGet, "/reviews/"+reviewID, token, nil)
	if status != http.StatusOK {
		return 0, false
	}
	var out struct {
		Data struct {
			HelpfulCount int `json:"helpful_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return 0, false
	}
	return out.Data.HelpfulCount, true
}

func (t *tester) helpful(ctx context.Context) bool {
	id, err := t.courseID(ctx, "IF101")
	if err != nil {
		fatal(err)
	}
	cid := strconv.Itoa(id)
	owner := t.users[0] // mhs001
	ownerToken := t.tokens[0]

	if _, err := t.pool.Exec(ctx,
		`INSERT INTO enrollments (course_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		id, owner.ID); err != nil {
		fatal("gagal mendaftarkan mhs001:", err)
	}
	if err := t.recount(ctx); err != nil {
		fatal("gagal menghitung ulang:", err)
	}

	if status, data := t.callJSON(http.MethodGet, "/courses/"+cid+"/reviews?limit=50", ownerToken, nil); status == http.StatusOK {
		var list struct {
			Data []struct {
				ID     string `json:"id"`
				UserID int    `json:"user_id"`
			} `json:"data"`
		}
		_ = json.Unmarshal(data, &list)
		for _, r := range list.Data {
			if r.UserID == owner.ID {
				t.callJSON(http.MethodDelete, "/reviews/"+r.ID, ownerToken, nil)
			}
		}
	}

	status, data := t.callJSON(http.MethodPost, "/courses/"+cid+"/reviews", ownerToken, map[string]any{
		"rating": 5, "comment": "Ulasan uji beban untuk penilaian membantu", "tags": []string{"uji-beban"},
	})
	if status != http.StatusCreated {
		fmt.Println("gagal membuat ulasan uji, status", status, string(data))
		return false
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(data, &created)
	reviewID := created.Data.ID
	if reviewID == "" {
		fmt.Println("id ulasan tidak terbaca dari response")
		return false
	}

	// A. 30 penilai berbeda (mhs002..mhs031).
	fmt.Println("A. 30 mahasiswa berbeda menilai 'membantu' serentak...")
	tallyA := fire(30, func(i int) string {
		return t.call(http.MethodPost, "/reviews/"+reviewID+"/helpful", t.tokens[1+i], nil)
	})
	printTally(tallyA)
	countA, okA := t.helpfulCount(reviewID, ownerToken)
	fmt.Printf("helpful_count setelah A : %d (harus 30)\n", countA)
	passA := okA && countA == 30 && tallyA["200 OK"] == 30

	// B. satu penilai (mhs032) menekan 20 kali serentak.
	fmt.Println("\nB. 1 mahasiswa (mhs032) menilai 20 kali serentak...")
	voterToken := t.tokens[31]
	tallyB := fire(20, func(i int) string {
		return t.call(http.MethodPost, "/reviews/"+reviewID+"/helpful", voterToken, nil)
	})
	printTally(tallyB)
	countB, okB := t.helpfulCount(reviewID, ownerToken)
	fmt.Printf("helpful_count setelah B : %d (harus 31)\n", countB)
	passB := okB && countB == 31 && tallyB["200 OK"] == 1 && tallyB["409 ALREADY_VOTED"] == 19

	fmt.Println()
	fmt.Printf("A (30 x 200, helpful_count = 30)               : %s\n", verdict(passA))
	fmt.Printf("B (1 x 200, 19 x 409 ALREADY_VOTED, count = 31) : %s\n", verdict(passB))
	return passA && passB
}

func verdict(ok bool) string {
	if ok {
		return "SESUAI"
	}
	return "TIDAK SESUAI"
}

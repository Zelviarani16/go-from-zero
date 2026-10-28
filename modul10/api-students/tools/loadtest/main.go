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
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"api-students/app/model"
	"api-students/config"
	"api-students/database"
	"api-students/helper"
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
	mongo  *mongo.Client
	client *http.Client
	admin  string
}

func main() {
	mode := flag.String("mode", "assign", "assign | double | switch | projects | check")
	base := flag.String("base", "http://localhost:3001", "alamat dasar server (tanpa /api/v1)")
	flag.Parse()

	config.LoadEnv()
	ctx := context.Background()

	pool, err := database.NewPool(ctx)
	if err != nil {
		fatal("gagal terhubung ke PostgreSQL:", err)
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

	if err := t.loadAdmin(ctx); err != nil {
		fatal("gagal menyiapkan token admin:", err)
	}

	ok := false
	switch *mode {
	case "assign":
		ok = t.assign(ctx)
	case "double":
		ok = t.double(ctx)
	case "switch":
		ok = t.switchMode(ctx)
	case "projects":
		mc, err := database.NewMongoClient(ctx)
		if err != nil {
			fatal("gagal terhubung ke MongoDB:", err)
		}
		defer func() { _ = mc.Disconnect(context.Background()) }()
		t.mongo = mc
		ok = t.projects(ctx)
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

func (t *tester) loadAdmin(ctx context.Context) error {
	var u model.User
	err := t.pool.QueryRow(ctx,
		`SELECT id, username, role FROM users
		 WHERE role = 'admin' AND is_active ORDER BY id LIMIT 1`).
		Scan(&u.ID, &u.Username, &u.Role)
	if err != nil {
		return fmt.Errorf("tidak ada akun admin aktif — daftar lewat /auth/register lalu ubah role-nya di database: %w", err)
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
	t.admin, err = jwtManager.GenerateAccess(u)
	return err
}

func (t *tester) ensureStudents(ctx context.Context, n int) ([]int, error) {
	ids := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		nim := fmt.Sprintf("LT%04d", i)
		if _, err := t.pool.Exec(ctx,
			`INSERT INTO students (nim, name) VALUES ($1, $2) ON CONFLICT (nim) DO NOTHING`,
			nim, "Mahasiswa Uji "+nim); err != nil {
			return nil, err
		}
		var id int
		if err := t.pool.QueryRow(ctx, "SELECT id FROM students WHERE nim = $1", nim).Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (t *tester) supervisor(ctx context.Context, label string, quota int) (int, error) {
	name := "LT Pembimbing " + label
	var id int
	err := t.pool.QueryRow(ctx,
		`INSERT INTO supervisors (name, quota) VALUES ($1, $2)
		 ON CONFLICT (name) DO UPDATE SET quota = EXCLUDED.quota, version = supervisors.version
		 RETURNING id`, name, quota).Scan(&id)
	return id, err
}

func (t *tester) reset(ctx context.Context) error {
	if _, err := t.pool.Exec(ctx,
		`DELETE FROM supervisions
		 WHERE student_id IN (SELECT id FROM students WHERE nim LIKE 'LT%')`); err != nil {
		return err
	}
	return t.recount(ctx)
}

func (t *tester) recount(ctx context.Context) error {
	_, err := t.pool.Exec(ctx,
		`UPDATE supervisors s
		 SET supervised_count = (SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id = s.id)`)
	return err
}

func (t *tester) call(method, path string, body any) string {
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, t.base+path, reader)
	if err != nil {
		return "ERR request"
	}
	req.Header.Set("Authorization", "Bearer "+t.admin)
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
	fmt.Println("hasil response:")
	for _, k := range keys {
		fmt.Printf("  %-28s : %d\n", k, tally[k])
	}
}

type supervisorState struct {
	Name    string
	Quota   int
	Counter int
	Rows    int
}

func (t *tester) states(ctx context.Context, ids ...int) ([]supervisorState, error) {
	var out []supervisorState
	for _, id := range ids {
		var s supervisorState
		err := t.pool.QueryRow(ctx,
			`SELECT s.name, s.quota, s.supervised_count,
			        (SELECT COUNT(*) FROM supervisions v WHERE v.supervisor_id = s.id)
			 FROM supervisors s WHERE s.id = $1`, id).
			Scan(&s.Name, &s.Quota, &s.Counter, &s.Rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func printStates(states []supervisorState) bool {
	ok := true
	fmt.Println("keadaan akhir di database:")
	for _, s := range states {
		verdict := "konsisten"
		if s.Counter != s.Rows || s.Rows > s.Quota {
			verdict = "TIDAK KONSISTEN"
			ok = false
		}
		fmt.Printf("  %-22s kuota=%d penghitung=%d baris_sebenarnya=%d  -> %s\n",
			s.Name, s.Quota, s.Counter, s.Rows, verdict)
	}
	return ok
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

func expect(label string, got, want int) bool {
	status := "SESUAI"
	ok := got == want
	if !ok {
		status = "TIDAK SESUAI"
	}
	fmt.Printf("harapan: %-34s %d (didapat %d) -> %s\n", label, want, got, status)
	return ok
}

func (t *tester) assign(ctx context.Context) bool {
	students, err := t.ensureStudents(ctx, 30)
	if err != nil {
		fatal("persiapan mahasiswa gagal:", err)
	}

	if err := t.reset(ctx); err != nil {
		fatal("gagal reset:", err)
	}
	sid, err := t.supervisor(ctx, "A", 3)
	if err != nil {
		fatal("persiapan pembimbing gagal:", err)
	}

	fmt.Println("30 mahasiswa ditetapkan serentak ke pembimbing berkuota 3...")
	startAt := time.Now()
	tally := fire(len(students), func(i int) string {
		return t.call(http.MethodPost, "/supervisors/"+strconv.Itoa(sid)+"/assign",
			map[string]int{"student_id": students[i]})
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	states, err := t.states(ctx, sid)
	if err != nil {
		fatal(err)
	}
	ok := printStates(states)
	ok = expect("penetapan sukses (201)", tally["201 OK"], 3) && ok
	ok = expect("ditolak SUPERVISOR_FULL (409)", tally["409 SUPERVISOR_FULL"], 27) && ok
	ok = expect("baris supervisions", states[0].Rows, 3) && ok
	return ok
}

func (t *tester) double(ctx context.Context) bool {
	students, err := t.ensureStudents(ctx, 1)
	if err != nil {
		fatal("persiapan mahasiswa gagal:", err)
	}

	if err := t.reset(ctx); err != nil {
		fatal("gagal reset:", err)
	}
	var sids []int
	for _, label := range []string{"A", "B", "C"} {
		id, err := t.supervisor(ctx, label, 10)
		if err != nil {
			fatal("persiapan pembimbing gagal:", err)
		}
		sids = append(sids, id)
	}

	const requests = 30
	fmt.Println("satu mahasiswa ditetapkan serentak ke 3 pembimbing berbeda (30 request)...")
	tally := fire(requests, func(i int) string {
		return t.call(http.MethodPost, "/supervisors/"+strconv.Itoa(sids[i%len(sids)])+"/assign",
			map[string]int{"student_id": students[0]})
	})
	printTally(tally)

	states, err := t.states(ctx, sids...)
	if err != nil {
		fatal(err)
	}
	ok := printStates(states)
	total := 0
	for _, s := range states {
		total += s.Rows
	}
	ok = expect("penetapan sukses (201)", tally["201 OK"], 1) && ok
	ok = expect("total baris bimbingan mahasiswa itu", total, 1) && ok
	return ok
}

func (t *tester) switchMode(ctx context.Context) bool {
	const perSide = 10
	students, err := t.ensureStudents(ctx, perSide*2)
	if err != nil {
		fatal("persiapan mahasiswa gagal:", err)
	}

	if err := t.reset(ctx); err != nil {
		fatal("gagal reset:", err)
	}
	a, err := t.supervisor(ctx, "A", 20)
	if err != nil {
		fatal(err)
	}
	b, err := t.supervisor(ctx, "B", 20)
	if err != nil {
		fatal(err)
	}

	for i, id := range students {
		sup := a
		if i >= perSide {
			sup = b
		}
		if _, err := t.pool.Exec(ctx,
			"INSERT INTO supervisions (student_id, supervisor_id) VALUES ($1, $2)", id, sup); err != nil {
			fatal("persiapan switch gagal:", err)
		}
	}
	if err := t.recount(ctx); err != nil {
		fatal(err)
	}

	fmt.Printf("%d+%d mahasiswa bertukar pembimbing berlawanan arah secara serentak...\n", perSide, perSide)
	before := t.deadlocks(ctx)

	startAt := time.Now()
	tally := fire(perSide*2, func(i int) string {
		to := b
		if i >= perSide {
			to = a
		}
		return t.call(http.MethodPost, "/supervisions/switch",
			map[string]int{"student_id": students[i], "to_supervisor_id": to})
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	time.Sleep(1500 * time.Millisecond)
	after := t.deadlocks(ctx)
	deadlocks := -1
	if before >= 0 && after >= 0 {
		deadlocks = after - before
		fmt.Printf("deadlock terdeteksi PostgreSQL selama uji: %d\n", deadlocks)
	} else {
		fmt.Println("deadlock terdeteksi PostgreSQL selama uji: tidak diketahui")
	}

	states, err := t.states(ctx, a, b)
	if err != nil {
		fatal(err)
	}
	ok := printStates(states)
	ok = expect("penggantian sukses (200)", tally["200 OK"], perSide*2) && ok
	if deadlocks >= 0 {
		ok = expect("deadlock", deadlocks, 0) && ok
	}
	return ok
}

func (t *tester) projects(ctx context.Context) bool {
	students, err := t.ensureStudents(ctx, 1)
	if err != nil {
		fatal("persiapan mahasiswa gagal:", err)
	}
	studentID := students[0]
	path := "/students/" + strconv.Itoa(studentID) + "/portfolio"

	coll := t.mongo.Database(config.GetEnv("MONGO_DATABASE", "db_api_students")).
		Collection("student_portfolios")
	if _, err := coll.DeleteOne(ctx, bson.M{"student_id": studentID}); err != nil {
		fatal("gagal membersihkan portofolio uji:", err)
	}

	seed := make([]map[string]any, 18)
	for i := range seed {
		seed[i] = map[string]any{
			"title":        fmt.Sprintf("Proyek Awal %02d", i+1),
			"technologies": []string{"Go", "PostgreSQL"},
			"year":         2025,
		}
	}
	got := t.call(http.MethodPut, path, map[string]any{
		"headline": "Mahasiswa uji beban", "bio": "Data uji, aman dihapus.", "projects": seed,
	})
	if got != "200 OK" {
		fatal("PUT portofolio awal gagal:", got)
	}
	fmt.Println("portofolio berisi 18 proyek; 10 penambahan proyek dikirim serentak (sisa 2 tempat)...")

	startAt := time.Now()
	tally := fire(10, func(i int) string {
		return t.call(http.MethodPost, path+"/projects", map[string]any{
			"title":        fmt.Sprintf("Proyek Serentak %02d", i+1),
			"technologies": []string{"Go", "MongoDB"},
			"year":         2026,
		})
	})
	elapsed := time.Since(startAt)

	printTally(tally)
	fmt.Printf("waktu total : %dms\n", elapsed.Milliseconds())

	var doc bson.M
	if err := coll.FindOne(ctx, bson.M{"student_id": studentID}).Decode(&doc); err != nil {
		fatal("gagal membaca portofolio dari MongoDB:", err)
	}
	count := 0
	if arr, ok := doc["projects"].(bson.A); ok {
		count = len(arr)
	}
	fmt.Printf("jumlah proyek di MongoDB: %d\n", count)

	ok := expect("penambahan sukses (201)", tally["201 OK"], 2)
	ok = expect("ditolak PROJECT_LIMIT (409)", tally["409 PROJECT_LIMIT"], 8) && ok
	ok = expect("jumlah proyek akhir", count, 20) && ok
	return ok
}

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

// localrun: giả lập tối thiểu AWS Lambda trên localhost để demo không cần tài khoản AWS/Docker.
//
//	Client --POST invoke--> localrun --GET /runtime/invocation/next--> function (lambda.Start)
//	Client <--result------- localrun <--POST /runtime/invocation/{id}/response-- function
//
// shortcut: một instance, không giới hạn bộ nhớ, không có Extensions API; demo scaling thật cần AWS.
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"time"
)

type result struct {
	body    []byte
	isError bool
}

type job struct {
	id    string
	event []byte
	start time.Time
	done  chan result
}

type emulator struct {
	jobs    chan *job
	mu      sync.Mutex
	pending map[string]*job
	timeout time.Duration
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// invoke: API phía client, cùng đường dẫn với AWS Lambda Runtime Interface Emulator.
func (e *emulator) invoke(w http.ResponseWriter, r *http.Request) {
	event, err := io.ReadAll(io.LimitReader(r.Body, 6<<20)) // Lambda giới hạn payload 6 MB
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	j := &job{id: newID(), event: event, done: make(chan result, 1)}
	log.Printf("START RequestId: %s", j.id)
	timer := time.NewTimer(e.timeout)
	defer timer.Stop()

	select {
	case e.jobs <- j:
	case <-r.Context().Done():
		return
	case <-timer.C:
		http.Error(w, "function busy", http.StatusGatewayTimeout)
		return
	}
	select {
	case res := <-j.done:
		log.Printf("END RequestId: %s", j.id)
		log.Printf("REPORT RequestId: %s Duration: %.2f ms", j.id, float64(time.Since(j.start).Microseconds())/1000)
		if res.isError {
			w.Header().Set("X-Amz-Function-Error", "Unhandled")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(res.body)
	case <-timer.C:
		e.take(j.id)
		log.Printf("RequestId: %s Task timed out after %s", j.id, e.timeout)
		http.Error(w, "Task timed out", http.StatusGatewayTimeout)
	case <-r.Context().Done():
		e.take(j.id)
	}
}

// next: function gọi để lấy event tiếp theo (long-poll, block đến khi có job).
func (e *emulator) next(w http.ResponseWriter, r *http.Request) {
	var j *job
	select {
	case j = <-e.jobs:
	case <-r.Context().Done():
		return
	}
	j.start = time.Now()
	e.mu.Lock()
	e.pending[j.id] = j
	e.mu.Unlock()
	h := w.Header()
	h.Set("Lambda-Runtime-Aws-Request-Id", j.id)
	h.Set("Lambda-Runtime-Deadline-Ms", fmt.Sprint(time.Now().Add(e.timeout).UnixMilli()))
	h.Set("Lambda-Runtime-Invoked-Function-Arn", "arn:aws:lambda:local:000000000000:function:myFunction")
	w.Write(j.event)
}

func (e *emulator) take(id string) *job {
	e.mu.Lock()
	defer e.mu.Unlock()
	j := e.pending[id]
	delete(e.pending, id)
	return j
}

func (e *emulator) reply(isError bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		j := e.take(r.PathValue("id"))
		if j == nil {
			http.Error(w, "unknown request id", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			body, isError = []byte(`{"errorMessage":"failed to read function response"}`), true
		}
		j.done <- result{body, isError}
		w.WriteHeader(http.StatusAccepted)
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "listen address")
	timeout := flag.Duration("timeout", 30*time.Second, "function timeout")
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: localrun [-addr host:port] [-timeout 30s] <function-binary>")
		os.Exit(2)
	}

	e := &emulator{jobs: make(chan *job), pending: map[string]*job{}, timeout: *timeout}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /2015-03-31/functions/function/invocations", e.invoke)
	mux.HandleFunc("GET /2018-06-01/runtime/invocation/next", e.next)
	mux.HandleFunc("POST /2018-06-01/runtime/invocation/{id}/response", e.reply(false))
	mux.HandleFunc("POST /2018-06-01/runtime/invocation/{id}/error", e.reply(true))
	mux.HandleFunc("POST /2018-06-01/runtime/init/error", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		log.Fatalf("INIT error: %s", b)
	})

	srv := &http.Server{Addr: *addr, Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmd := exec.CommandContext(ctx, flag.Arg(0))
	cmd.Env = append(os.Environ(), "AWS_LAMBDA_RUNTIME_API="+*addr, "AWS_LAMBDA_FUNCTION_NAME=myFunction")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	log.Printf("localrun listening on http://%s, starting function %s (cold start)", *addr, flag.Arg(0))
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	err := cmd.Wait()
	if ctx.Err() == nil {
		log.Printf("function process exited: %v", err)
	}
	srv.Close()
}

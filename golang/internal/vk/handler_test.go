package vk

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ------ Тестовые хелперы ------
const testSecret = "test-secret"

// mockProcessor - фейковая реализация MessageProcessor
// Вместо реальной логики он просто складывает вызовы в каналы,
// чтобы тест мог дождаться вызова и проверить аргументы

type mockProcessor struct {
	newMsgCh chan *dto.MessageDetails
	eventCh  chan *dto.MessageEventObject
	newErr   error
	eventErr error
}

func newMockProcessor() *mockProcessor {
	return &mockProcessor{
		newMsgCh: make(chan *dto.MessageDetails, 1),
		eventCh:  make(chan *dto.MessageEventObject, 1),
	}
}

func (m *mockProcessor) ProcessNewMessage(ctx context.Context, msg *dto.MessageDetails) error {
	m.newMsgCh <- msg
	return m.newErr
}

func (m *mockProcessor) ProcessMessageEvent(ctx context.Context, event *dto.MessageEventObject) error {
	m.eventCh <- event
	return m.eventErr
}

// newTestHandler собирает Handler с тестовым конфигом и переданным процессором.
func newTestHandler(t *testing.T, proc MessageProcessor) *Handler {
	t.Helper()

	return NewHandler(
		testLogger(t),
		proc,
		&config.VKConfig{AccessToken: testSecret},
		nil,
	)
}

// testLogger возвращает логгер, который никуда не пишет.
// замените на ваш реальноый конструктор если он дешевый.
func testLogger(t *testing.T) *log.Logger {
	t.Helper()

	logger, err := log.New("test.log")
	if err != nil {
		t.Fatal(err)
	}
	return logger
}

func TestHandler_InvalidSecret(t *testing.T) {
	proc := newMockProcessor()
	h := newTestHandler(t, proc)

	body := `{"type": "message_new", "secret": "wrong", "object": {}}`
	rec := httptest.NewRecorder()
	h.Handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}

	if len(proc.newMsgCh) != 0 || len(proc.eventCh) != 0 {
		t.Error("processor must not be called on invalid secret")
	}
}

func TestHandler_BrokenJSON(t *testing.T) {
	proc := newMockProcessor()
	h := newTestHandler(t, proc)

	rec := httptest.NewRecorder()
	h.Handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{not json}")))

	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}

	if len(proc.newMsgCh) != 0 {
		t.Error("processor must not be called on broken json")
	}
}

func TestHandler_MessageNew(t *testing.T) {
	proc := newMockProcessor()
	h := newTestHandler(t, proc)

	body := `{"type":"message_new","secret":"` + testSecret + `",
		"object":{"message":{"from_id":42,"peer_id":42,"text":"hi"}}}`

	rec := httptest.NewRecorder()
	h.Handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "ok")
	}

	select {
	case msg := <-proc.newMsgCh:
		if msg.FromID != 42 {
			t.Errorf("FromID = %d, want 42", msg.FromID)
		}

		if msg.Text != "hi" {
			t.Errorf("Text = %q, want \"hi\"", msg.Text)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestHandler_MessageEvent(t *testing.T) {
	proc := newMockProcessor()
	h := newTestHandler(t, proc)

	body := `{"type":"message_event","secret":"` + testSecret + `",
		"object":{"event_id":"ev1","user_id":42,"peer_id":42,"payload":{"action":"register"}}}`
	rec := httptest.NewRecorder()
	h.Handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q, want ok", rec.Body.String())
	}

	select {
	case ev := <-proc.eventCh:
		if ev.EventID != "ev1" {
			t.Errorf("EventID = %q, want ev1", ev.EventID)
		}
	case <-time.After(time.Second):
		t.Fatal("ProcessMessageEvent was not called")
	}
}

func TestHandler_UnknownType(t *testing.T) {
	proc := newMockProcessor()
	h := newTestHandler(t, proc)

	body := `{"type":"unknown","secret":"` + testSecret + `","object":{}}`
	rec := httptest.NewRecorder()
	h.Handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	// "ok" пишется ДО switch — это важное поведение контракта с VK
	if rec.Body.String() != "ok" {
		t.Errorf("body = %q, want ok", rec.Body.String())
	}
	if len(proc.newMsgCh) != 0 {
		t.Error("processor must not be called on unknown type")
	}
}

func TestHandler_Health(t *testing.T) {
	h := newTestHandler(t, newMockProcessor())
	rec := httptest.NewRecorder()
	h.Health(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Body.String() != "Hello World" {
		t.Errorf("body = %q, want Hello World", rec.Body.String())
	}
}

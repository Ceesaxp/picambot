package bot

import (
	"context"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"picambot/internal/state"
)

func press(b *Bot, from int64, data string) {
	b.handleCallback(context.Background(), &tgbotapi.CallbackQuery{
		ID: "1", From: &tgbotapi.User{ID: from}, Data: data,
		Message: &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 0}},
	})
}

func TestCallbackRunsCommands(t *testing.T) {
	b, mc := newControlBot(t, state.StateSleep)
	press(b, 42, "cmd:run")
	if b.fsm.Current() != state.StateMonitoring || mc.start != 1 {
		t.Fatalf("run button: state=%s start=%d", b.fsm.Current(), mc.start)
	}
	press(b, 42, "cmd:detect")
	if b.fsm.Current() != state.StateDetecting {
		t.Fatalf("detect button: state=%s", b.fsm.Current())
	}
	press(b, 42, "cmd:stop")
	if b.fsm.Current() != state.StateSleep {
		t.Fatalf("stop button: state=%s", b.fsm.Current())
	}
}

func TestCallbackRejectsUnauthorisedAndJunk(t *testing.T) {
	b, mc := newControlBot(t, state.StateSleep)
	press(b, 99, "cmd:run")
	press(b, 42, "garbage")
	if mc.start != 0 || b.fsm.Current() != state.StateSleep {
		t.Fatal("unauthorised or malformed callback changed state")
	}
}

func TestMenuKeyboardMatchesState(t *testing.T) {
	for _, s := range []state.State{state.StateSleep, state.StateMonitoring, state.StateDetecting, state.StateRecording} {
		for _, row := range menuKeyboard(s).InlineKeyboard {
			for _, btn := range row {
				if btn.CallbackData == nil || len(*btn.CallbackData) > 64 {
					t.Fatalf("%s: bad callback data on %q", s, btn.Text)
				}
			}
		}
	}
}

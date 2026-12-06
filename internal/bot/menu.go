package bot

import (
	"context"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"picambot/internal/state"
)

// callbackPrefix marks callback data that carries a bot command, e.g. "cmd:record 10".
const callbackPrefix = "cmd:"

func cmdButton(label, command string) tgbotapi.InlineKeyboardButton {
	return tgbotapi.NewInlineKeyboardButtonData(label, callbackPrefix+command)
}

// menuKeyboard returns the buttons that are valid in the given state.
func menuKeyboard(s state.State) tgbotapi.InlineKeyboardMarkup {
	switch s {
	case state.StateSleep:
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(cmdButton("▶️ Run", "run")),
			tgbotapi.NewInlineKeyboardRow(cmdButton("ℹ️ Status", "status")),
		)
	case state.StateRecording:
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(cmdButton("⏹ Stop", "stop"), cmdButton("ℹ️ Status", "status")),
		)
	case state.StateDetecting:
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(cmdButton("📷 Snapshot", "snapshot")),
			tgbotapi.NewInlineKeyboardRow(cmdButton("🔕 Stop detect", "stopdetect"), cmdButton("⏹ Stop", "stop")),
			tgbotapi.NewInlineKeyboardRow(cmdButton("ℹ️ Status", "status")),
		)
	default: // monitoring
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(cmdButton("📷 Snapshot", "snapshot")),
			tgbotapi.NewInlineKeyboardRow(
				cmdButton("🎥 10s", "record 10"),
				cmdButton("🎥 30s", "record 30"),
				cmdButton("🎥 60s", "record 60"),
			),
			tgbotapi.NewInlineKeyboardRow(cmdButton("🔔 Detect", "detect"), cmdButton("⏹ Stop", "stop")),
			tgbotapi.NewInlineKeyboardRow(cmdButton("ℹ️ Status", "status")),
		)
	}
}

// replyMenu sends text with the state-appropriate button keyboard attached.
func (b *Bot) replyMenu(ctx context.Context, text string) {
	if err := b.sender.SendTextWithKeyboard(ctx, text, menuKeyboard(b.fsm.Current())); err != nil {
		b.logger.Error("reply failed", "err", err)
	}
}

func (b *Bot) handleMenu(ctx context.Context, _ *tgbotapi.Message) {
	b.replyMenu(ctx, "Camera controls:")
}

// handleCallback turns a button press into the equivalent command message and
// dispatches it, so buttons share auth, locking and validation with typed commands.
func (b *Bot) handleCallback(ctx context.Context, cq *tgbotapi.CallbackQuery) {
	if b.api != nil {
		// Always acknowledge, or Telegram shows a spinner on the button.
		if _, err := b.api.Request(tgbotapi.NewCallback(cq.ID, "")); err != nil {
			b.logger.Warn("answer callback failed", "err", err)
		}
	}
	if cq.Message == nil || cq.Message.Chat == nil || !strings.HasPrefix(cq.Data, callbackPrefix) {
		return
	}
	text := "/" + strings.TrimPrefix(cq.Data, callbackPrefix)
	cmdLen := len(text)
	if i := strings.IndexByte(text, ' '); i >= 0 {
		cmdLen = i
	}
	b.dispatch(ctx, &tgbotapi.Message{
		From:     cq.From, // the presser, so auth checks the right user
		Chat:     cq.Message.Chat,
		Text:     text,
		Entities: []tgbotapi.MessageEntity{{Type: "bot_command", Offset: 0, Length: cmdLen}},
	})
}

// internal/bot/service.go
package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"tg_coin_game_backend/internal/config"
	"tg_coin_game_backend/internal/repository"
)

const (
	btnBalance  = "💰 Проверить баланс"
	btnWithdraw = "💸 Вывести деньги"
	btnStatus   = "📄 Статус заявки"
	btnCancel   = "❌ Отмена"
)

const (
	withdrawStepNone = -1
	withdrawStepBank = 0
	withdrawStepCard = 1
)

const minWithdrawAmount = 100.0

// Сессия вывода средств (FSM)
type WithdrawSession struct {
	Step int

	UserID     uuid.UUID
	TelegramID string

	BankName   string
	CardNumber string

	// Выводим ВСЮ сумму (текущий баланс на момент старта)
	Amount float64
}

type Service struct {
	cfg              config.Config
	bot              *tgbotapi.BotAPI
	withdrawSessions map[int64]*WithdrawSession // key = chatID
	pool             *pgxpool.Pool
}

func NewService(cfg config.Config, api *tgbotapi.BotAPI, pool *pgxpool.Pool) (*Service, error) {
	return &Service{
		cfg:              cfg,
		bot:              api,
		withdrawSessions: make(map[int64]*WithdrawSession),
		pool:             pool,
	}, nil
}

// Запуск long polling
func (s *Service) Run() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := s.bot.GetUpdatesChan(u)

	log.Println("Telegram bot started, waiting for updates...")

	for update := range updates {
		if update.Message == nil {
			continue
		}

		msg := update.Message

		if msg.IsCommand() {
			s.handleCommand(msg)
			continue
		}

		s.handleMessage(msg)
	}

	return nil
}

// ================== ROUTING ==================

func (s *Service) handleCommand(msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		s.handleStart(msg)
	default:
		s.sendText(msg.Chat.ID, "Неизвестная команда. Используй /start")
	}
}

func (s *Service) handleMessage(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	text := strings.TrimSpace(msg.Text)

	// Если пользователь нажал Cancel — отменяем сессию (если есть)
	if text == btnCancel {
		s.handleCancel(msg)
		return
	}

	// Если есть активная сессия вывода — обрабатываем её приоритетно
	if sess, ok := s.withdrawSessions[chatID]; ok && sess.Step != withdrawStepNone {
		s.handleWithdrawFlow(msg, sess)
		return
	}

	switch text {
	case btnBalance:
		s.handleBalance(msg)
	case btnWithdraw:
		s.handleWithdrawStart(msg)
	case btnStatus:
		s.handleStatus(msg)
	default:
		s.sendText(chatID, "Я тебя не понял. Нажми кнопку на клавиатуре ниже 👇")
	}
}

// ================== UI HELPERS ==================

func (s *Service) mainKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(btnBalance),
			tgbotapi.NewKeyboardButton(btnWithdraw),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(btnStatus),
		),
	)
}

func (s *Service) cancelKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(btnCancel),
		),
	)
}

// ================== HANDLERS ==================

// /start + клавиатура
func (s *Service) handleStart(msg *tgbotapi.Message) {
	text := "Привет! Это бот игры Рубль.\nВыбери действие:"
	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ReplyMarkup = s.mainKeyboard()

	if _, err := s.bot.Send(reply); err != nil {
		log.Println("handleStart send error:", err)
	}
}

// Проверка баланса — реальный запрос в БД по telegram_id
func (s *Service) handleBalance(msg *tgbotapi.Message) {
	ctx := context.Background()
	tgID := strconv.FormatInt(msg.From.ID, 10)

	var balance float64
	err := s.pool.QueryRow(ctx, repository.GetUserBalanceByTelegramIDQuery(), tgID).Scan(&balance)
	if err != nil {
		log.Println("handleBalance QueryRow error:", err)
		s.sendText(msg.Chat.ID, "Не удалось получить баланс. Возможно, ты ещё ни разу не заходил в игру.")
		return
	}

	s.sendText(msg.Chat.ID, fmt.Sprintf("Твой баланс: %.3f ₽", balance))
}

// 1) Пользователь нажал "Вывести деньги"
// - проверяем, что баланс >= 100
// - проверяем, что нет pending-заявки
// - стартуем создание заявки: спрашиваем банк, потом карту, и только после этого создаём заявку
func (s *Service) handleWithdrawStart(msg *tgbotapi.Message) {
	ctx := context.Background()
	chatID := msg.Chat.ID
	tgID := strconv.FormatInt(msg.From.ID, 10)

	// Находим пользователя + текущий баланс
	var userID uuid.UUID
	var balance float64
	err := s.pool.QueryRow(ctx, repository.GetUserIDAndBalanceByTelegramIDQuery(), tgID).
		Scan(&userID, &balance)
	if err != nil {
		log.Println("handleWithdrawStart GetUserIDAndBalance error:", err)
		s.sendText(chatID, "Не нашёл тебя в базе. Сначала зайди в игру через мини-приложение.")
		return
	}

	// Баланс >= 100
	if balance < minWithdrawAmount {
		s.sendText(chatID, fmt.Sprintf("Вывод доступен от %.0f ₽.\nТвой баланс: %.2f ₽", minWithdrawAmount, balance))
		return
	}

	// Может быть только 1 активная заявка (pending)
	var hasPending bool
	err = s.pool.QueryRow(ctx, repository.HasPendingWithdrawRequestByUserIDQuery(), userID).Scan(&hasPending)
	if err != nil {
		log.Println("handleWithdrawStart HasPendingWithdrawRequest error:", err)
		s.sendText(chatID, "Не удалось проверить активные заявки. Попробуй позже.")
		return
	}
	if hasPending {
		s.sendText(chatID, "У тебя уже есть активная заявка на вывод. Нажми «📄 Статус заявки».")
		return
	}

	// Стартуем FSM: сначала банк, затем карта, сумма = весь баланс
	s.withdrawSessions[chatID] = &WithdrawSession{
		Step:       withdrawStepBank,
		UserID:     userID,
		TelegramID: tgID,
		Amount:     balance,
	}

	reply := tgbotapi.NewMessage(chatID, fmt.Sprintf("Сумма вывода будет: %.2f ₽\n\nНапиши название банка:", balance))
	reply.ReplyMarkup = s.cancelKeyboard()

	if _, err := s.bot.Send(reply); err != nil {
		log.Println("handleWithdrawStart send error:", err)
	}
}

// ❌ Отмена во время создания заявки
func (s *Service) handleCancel(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	if _, ok := s.withdrawSessions[chatID]; ok {
		delete(s.withdrawSessions, chatID)

		reply := tgbotapi.NewMessage(chatID, "Ок, отменил создание заявки ✅")
		reply.ReplyMarkup = s.mainKeyboard()
		if _, err := s.bot.Send(reply); err != nil {
			log.Println("handleCancel send error:", err)
		}
		return
	}

	reply := tgbotapi.NewMessage(chatID, "Сейчас нечего отменять 🙂")
	reply.ReplyMarkup = s.mainKeyboard()
	if _, err := s.bot.Send(reply); err != nil {
		log.Println("handleCancel send error:", err)
	}
}

// FSM: банк -> карта -> создаём заявку (на всю сумму)
func (s *Service) handleWithdrawFlow(msg *tgbotapi.Message, sess *WithdrawSession) {
	ctx := context.Background()
	chatID := msg.Chat.ID
	text := strings.TrimSpace(msg.Text)

	switch sess.Step {
	case withdrawStepBank:
		if len(text) < 2 {
			s.sendText(chatID, "Напиши название банка (минимум 2 символа) или нажми ❌ Отмена.")
			return
		}
		sess.BankName = text
		sess.Step = withdrawStepCard

		reply := tgbotapi.NewMessage(chatID, "Теперь введи номер карты (можно с пробелами):")
		reply.ReplyMarkup = s.cancelKeyboard()
		if _, err := s.bot.Send(reply); err != nil {
			log.Println("handleWithdrawFlow send bank->card error:", err)
		}
		return

	case withdrawStepCard:
		cardRaw := text
		card := strings.ReplaceAll(cardRaw, " ", "")
		if len(card) < 12 {
			s.sendText(chatID, "Номер карты выглядит слишком коротким. Введи ещё раз или нажми ❌ Отмена.")
			return
		}
		sess.CardNumber = cardRaw

		// Ещё раз проверяем pending (на всякий случай)
		var hasPending bool
		err := s.pool.QueryRow(ctx, repository.HasPendingWithdrawRequestByUserIDQuery(), sess.UserID).Scan(&hasPending)
		if err != nil {
			log.Println("handleWithdrawFlow HasPendingWithdrawRequest error:", err)
			s.sendText(chatID, "Не удалось проверить активные заявки. Попробуй позже.")
			return
		}
		if hasPending {
			s.sendText(chatID, "У тебя уже есть активная заявка на вывод. Нажми «📄 Статус заявки».")
			delete(s.withdrawSessions, chatID)
			return
		}

		// Создаём заявку на всю сумму
		var reqID uuid.UUID
		err = s.pool.QueryRow(
			ctx,
			repository.CreateWithdrawRequestQuery(),
			sess.UserID,
			sess.TelegramID,
			sess.CardNumber,
			sess.BankName,
			sess.Amount,
		).Scan(&reqID)
		if err != nil {
			log.Println("handleWithdrawFlow CreateWithdrawRequest error:", err)
			s.sendText(chatID, "Не удалось создать заявку. Попробуй позже.")
			return
		}

		// Лог в user_actions (optional)
		details := map[string]any{
			"request_id":  reqID.String(),
			"bank_name":   sess.BankName,
			"card_number": sess.CardNumber,
			"amount":      sess.Amount,
			"source":      "bot",
		}
		detailsJSON, _ := json.Marshal(details)

		if _, err := s.pool.Exec(ctx,
			repository.InsertUserActionQuery(),
			sess.UserID,
			sess.TelegramID,
			"withdraw_request",
			detailsJSON,
		); err != nil {
			log.Println("handleWithdrawFlow InsertUserAction error:", err)
		}

		// Убираем сессию и возвращаем основную клавиатуру
		delete(s.withdrawSessions, chatID)

		reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
			"✅ Заявка создана и отправлена на рассмотрение!\n\nСумма: %.2f ₽\nБанк: %s\nКарта: %s",
			sess.Amount, sess.BankName, sess.CardNumber,
		))
		reply.ReplyMarkup = s.mainKeyboard()
		if _, err := s.bot.Send(reply); err != nil {
			log.Println("handleWithdrawFlow final send error:", err)
		}
		return

	default:
		delete(s.withdrawSessions, chatID)
		reply := tgbotapi.NewMessage(chatID, "Что-то пошло не так, начни заново через «💸 Вывести деньги».")
		reply.ReplyMarkup = s.mainKeyboard()
		if _, err := s.bot.Send(reply); err != nil {
			log.Println("handleWithdrawFlow default send error:", err)
		}
		return
	}
}

// Статус заявки — показываем активную pending, если нет — последнюю
func (s *Service) handleStatus(msg *tgbotapi.Message) {
	ctx := context.Background()
	tgID := strconv.FormatInt(msg.From.ID, 10)

	var status string
	var amount float64
	var createdAt string

	err := s.pool.QueryRow(ctx, repository.GetLatestWithdrawStatusByTelegramIDQuery(), tgID).
		Scan(&status, &amount, &createdAt)
	if err != nil {
		s.sendText(msg.Chat.ID, "Заявок на вывод пока нет.")
		return
	}

	s.sendText(msg.Chat.ID, fmt.Sprintf("Статус заявки: %s\nСумма: %.2f ₽\nСоздана: %s", status, amount, createdAt))
}

// Утилита для отправки текста
func (s *Service) sendText(chatID int64, text string) {
	m := tgbotapi.NewMessage(chatID, text)
	if _, err := s.bot.Send(m); err != nil {
		log.Println("sendText error:", err)
	}
}

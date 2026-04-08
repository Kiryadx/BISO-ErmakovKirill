package main

import (
	"fmt"
	"sync"
	"time"
)

// Observer — интерфейс наблюдателя
type Observer interface {
	Update(event string, data map[string]interface{})
}

// Subject — интерфейс издателя
type Subject interface {
	Subscribe(observer Observer)
	Unsubscribe(observer Observer)
	Notify(event string, data map[string]interface{})
}

// TaskSubject — конкретный издатель (задача)
type TaskSubject struct {
	id          int
	title       string
	status      string
	assigneeID  int
	observers   []Observer
	mu          sync.RWMutex
}

func NewTaskSubject(id int, title string) *TaskSubject {
	return &TaskSubject{
		id:        id,
		title:     title,
		status:    "TODO",
		observers: make([]Observer, 0),
	}
}

func (t *TaskSubject) Subscribe(observer Observer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.observers = append(t.observers, observer)
	fmt.Printf("[Задача #%d] Подписан новый наблюдатель\n", t.id)
}

func (t *TaskSubject) Unsubscribe(observer Observer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, obs := range t.observers {
		if obs == observer {
			t.observers = append(t.observers[:i], t.observers[i+1:]...)
			fmt.Printf("[Задача #%d] Наблюдатель отписан\n", t.id)
			break
		}
	}
}

func (t *TaskSubject) Notify(event string, data map[string]interface{}) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	data["task_id"] = t.id
	data["task_title"] = t.title
	
	for _, observer := range t.observers {
		observer.Update(event, data)
	}
}

func (t *TaskSubject) SetStatus(status string) {
	oldStatus := t.status
	t.status = status
	fmt.Printf("[Задача #%d] Статус изменён: %s -> %s\n", t.id, oldStatus, status)
	t.Notify("status_changed", map[string]interface{}{
		"old_status": oldStatus,
		"new_status": status,
	})
}

func (t *TaskSubject) SetAssignee(userID int) {
	oldAssignee := t.assigneeID
	t.assigneeID = userID
	fmt.Printf("[Задача #%d] Исполнитель изменён: %d -> %d\n", t.id, oldAssignee, userID)
	t.Notify("assignee_changed", map[string]interface{}{
		"old_assignee": oldAssignee,
		"new_assignee": userID,
	})
}

func (t *TaskSubject) AddComment(comment string) {
	fmt.Printf("[Задача #%d] Добавлен комментарий: %s\n", t.id, comment)
	t.Notify("comment_added", map[string]interface{}{
		"comment": comment,
	})
}

// EmailNotifier — наблюдатель для email-уведомлений
type EmailNotifier struct {
	email string
}

func NewEmailNotifier(email string) *EmailNotifier {
	return &EmailNotifier{email: email}
}

func (e *EmailNotifier) Update(event string, data map[string]interface{}) {
	fmt.Printf("[Email] %s: уведомление на %s\n", event, e.email)
	if taskTitle, ok := data["task_title"].(string); ok {
		fmt.Printf("Задача: %s\n", taskTitle)
	}
}

// TelegramNotifier — наблюдатель для Telegram-уведомлений
type TelegramNotifier struct {
	chatID string
}

func NewTelegramNotifier(chatID string) *TelegramNotifier {
	return &TelegramNotifier{chatID: chatID}
}

func (t *TelegramNotifier) Update(event string, data map[string]interface{}) {
	fmt.Printf("[Telegram] %s: уведомление для %s\n", event, t.chatID)
	if taskTitle, ok := data["task_title"].(string); ok {
		fmt.Printf("Задача: %s\n", taskTitle)
	}
}

// WebSocketNotifier — наблюдатель для WebSocket-уведомлений
type WebSocketNotifier struct {
	userID int
}

func NewWebSocketNotifier(userID int) *WebSocketNotifier {
	return &WebSocketNotifier{userID: userID}
}

func (w *WebSocketNotifier) Update(event string, data map[string]interface{}) {
	fmt.Printf("[WebSocket] %s: уведомление для пользователя #%d\n", event, w.userID)
	if taskTitle, ok := data["task_title"].(string); ok {
		fmt.Printf("Задача: %s\n", taskTitle)
	}
}

// SMSNotifier — наблюдатель для SMS-уведомлений
type SMSNotifier struct {
	phone string
}

func NewSMSNotifier(phone string) *SMSNotifier {
	return &SMSNotifier{phone: phone}
}

func (s *SMSNotifier) Update(event string, data map[string]interface{}) {
	fmt.Printf("[SMS] %s: уведомление на %s\n", event, s.phone)
	if taskTitle, ok := data["task_title"].(string); ok {
		fmt.Printf("Задача: %s\n", taskTitle)
	}
}

// NotificationManager — Singleton для централизованного управления уведомлениями
type NotificationManager struct {
	observers        []Observer
	subscriptionMap  map[int][]Observer
	mu               sync.RWMutex
}

var (
	instance *NotificationManager
	once     sync.Once
)

func GetNotificationManager() *NotificationManager {
	once.Do(func() {
		instance = &NotificationManager{
			observers:       make([]Observer, 0),
			subscriptionMap: make(map[int][]Observer),
		}
		fmt.Println("NotificationManager инициализирован (Singleton)")
	})
	return instance
}

func (nm *NotificationManager) RegisterGlobalObserver(observer Observer) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.observers = append(nm.observers, observer)
	fmt.Printf("[NotificationManager] Зарегистрирован глобальный наблюдатель\n")
}

func (nm *NotificationManager) SubscribeToTask(taskID int, observer Observer) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.subscriptionMap[taskID] = append(nm.subscriptionMap[taskID], observer)
	fmt.Printf("[NotificationManager] Подписка наблюдателя на задачу #%d\n", taskID)
}

func (nm *NotificationManager) NotifyTask(taskID int, event string, data map[string]interface{}) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()
	
	// Уведомляем глобальных наблюдателей
	for _, observer := range nm.observers {
		observer.Update(event, data)
	}
	
	// Уведомляем подписанных на конкретную задачу
	if observers, ok := nm.subscriptionMap[taskID]; ok {
		for _, observer := range observers {
			observer.Update(event, data)
		}
	}
}

// Демонстрация работы
func main() {
	fmt.Println("=== Демонстрация паттерна Observer ===\n")
	
	// Создаём задачу
	task := NewTaskSubject(1, "Реализовать паттерн Observer")
	
	// Создаём наблюдателей
	emailNotifier := NewEmailNotifier("team@example.com")
	telegramNotifier := NewTelegramNotifier("channel_123")
	websocketNotifier := NewWebSocketNotifier(101)
	smsNotifier := NewSMSNotifier("+79001234567")
	
	// Подписываем наблюдателей на задачу
	fmt.Println("--- Подписка наблюдателей ---")
	task.Subscribe(emailNotifier)
	task.Subscribe(telegramNotifier)
	task.Subscribe(websocketNotifier)
	task.Subscribe(smsNotifier)
	
	fmt.Println("\n--- Изменение статуса задачи ---")
	task.SetStatus("IN_PROGRESS")
	
	time.Sleep(500 * time.Millisecond)
	
	fmt.Println("\n--- Назначение исполнителя ---")
	task.SetAssignee(102)
	
	time.Sleep(500 * time.Millisecond)
	
	fmt.Println("\n--- Добавление комментария ---")
	task.AddComment("Нужно реализовать до пятницы")
	
	time.Sleep(500 * time.Millisecond)
	
	fmt.Println("\n--- Отписка SMS-наблюдателя ---")
	task.Unsubscribe(smsNotifier)
	
	fmt.Println("\n--- Ещё одно изменение статуса ---")
	task.SetStatus("DONE")
	
	fmt.Println("\n=== Демонстрация Singleton NotificationManager ===\n")
	
	// Используем Singleton менеджер
	manager := GetNotificationManager()
	manager2 := GetNotificationManager()
	
	if manager == manager2 {
		fmt.Println("NotificationManager действительно является Singleton (один экземпляр)")
	}
	
	// Регистрируем глобального наблюдателя
	globalLogger := NewEmailNotifier("logs@example.com")
	manager.RegisterGlobalObserver(globalLogger)
	
	// Создаём новую задачу
	task2 := NewTaskSubject(2, "Обновить документацию")
	
	// Подписываем менеджер на задачу
	manager.SubscribeToTask(task2.id, NewTelegramNotifier("admin_chat"))
	
	fmt.Println("\n--- События через NotificationManager ---")
	task2.SetStatus("TODO")
	
	fmt.Println("\n=== Демонстрация завершена ===")
}
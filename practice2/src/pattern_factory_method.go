package main

import (
	"fmt"
	"time"
)

// TaskStatus — статус задачи
type TaskStatus string

const (
	StatusTodo       TaskStatus = "TODO"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusReview     TaskStatus = "REVIEW"
	StatusDone       TaskStatus = "DONE"
)

// TaskInterface — интерфейс продукта
type TaskInterface interface {
	GetID() int
	GetTitle() string
	GetDescription() string
	GetStatus() TaskStatus
	SetStatus(status TaskStatus)
	GetCreatedAt() time.Time
	GetAssigneeID() int
	SetAssigneeID(userID int)
	Validate() error
}

// BaseTask — абстрактная базовая структура (встраивается в конкретные задачи)
type BaseTask struct {
	id          int
	title       string
	description string
	status      TaskStatus
	createdAt   time.Time
	assigneeID  int
}

func (b *BaseTask) GetID() int               { return b.id }
func (b *BaseTask) GetTitle() string         { return b.title }
func (b *BaseTask) GetDescription() string   { return b.description }
func (b *BaseTask) GetStatus() TaskStatus    { return b.status }
func (b *BaseTask) SetStatus(status TaskStatus) { b.status = status }
func (b *BaseTask) GetCreatedAt() time.Time  { return b.createdAt }
func (b *BaseTask) GetAssigneeID() int       { return b.assigneeID }
func (b *BaseTask) SetAssigneeID(userID int) { b.assigneeID = userID }

// BugTask — задача типа "Ошибка"
type BugTask struct {
	BaseTask
	severity         string   // critical, major, minor
	stepsToReproduce []string
	affectedVersion  string
}

func (b *BugTask) GetSeverity() string          { return b.severity }
func (b *BugTask) GetStepsToReproduce() []string { return b.stepsToReproduce }
func (b *BugTask) GetAffectedVersion() string   { return b.affectedVersion }

func (b *BugTask) Validate() error {
	if b.title == "" {
		return fmt.Errorf("название задачи не может быть пустым")
	}
	if b.severity == "" {
		return fmt.Errorf("для ошибки необходимо указать критичность")
	}
	if b.affectedVersion == "" {
		return fmt.Errorf("для ошибки необходимо указать затронутую версию")
	}
	return nil
}

// FeatureTask — задача типа "Новая функциональность"
type FeatureTask struct {
	BaseTask
	estimatedHours int
	requirements   []string
	priority       string // high, medium, low
}

func (f *FeatureTask) GetEstimatedHours() int    { return f.estimatedHours }
func (f *FeatureTask) GetRequirements() []string { return f.requirements }
func (f *FeatureTask) GetPriority() string       { return f.priority }

func (f *FeatureTask) Validate() error {
	if f.title == "" {
		return fmt.Errorf("название задачи не может быть пустым")
	}
	if f.estimatedHours <= 0 {
		return fmt.Errorf("для функциональности необходимо указать время реализации > 0")
	}
	return nil
}

// ResearchTask — задача типа "Исследование"
type ResearchTask struct {
	BaseTask
	hypothesis string
	sources    []string
	deadline   time.Time
}

func (r *ResearchTask) GetHypothesis() string { return r.hypothesis }
func (r *ResearchTask) GetSources() []string  { return r.sources }
func (r *ResearchTask) GetDeadline() time.Time { return r.deadline }

func (r *ResearchTask) Validate() error {
	if r.title == "" {
		return fmt.Errorf("название задачи не может быть пустым")
	}
	if r.hypothesis == "" {
		return fmt.Errorf("для исследования необходимо сформулировать гипотезу")
	}
	return nil
}

// TaskFactory — интерфейс фабрики
type TaskFactory interface {
	CreateTask(title, description string, assigneeID int) TaskInterface
	GetTaskType() string
}

// BugTaskFactory — фабрика для создания BugTask
type BugTaskFactory struct {
	defaultSeverity string
}

func NewBugTaskFactory(defaultSeverity string) *BugTaskFactory {
	return &BugTaskFactory{defaultSeverity: defaultSeverity}
}

func (f *BugTaskFactory) CreateTask(title, description string, assigneeID int) TaskInterface {
	return &BugTask{
		BaseTask: BaseTask{
			id:          generateID(),
			title:       title,
			description: description,
			status:      StatusTodo,
			createdAt:   time.Now(),
			assigneeID:  assigneeID,
		},
		severity:         f.defaultSeverity,
		stepsToReproduce: []string{},
		affectedVersion:  "1.0.0",
	}
}

func (f *BugTaskFactory) GetTaskType() string {
	return "Bug"
}

func (f *BugTaskFactory) SetDefaultSeverity(severity string) {
	f.defaultSeverity = severity
}

// FeatureTaskFactory — фабрика для создания FeatureTask
type FeatureTaskFactory struct {
	defaultPriority string
}

func NewFeatureTaskFactory(defaultPriority string) *FeatureTaskFactory {
	return &FeatureTaskFactory{defaultPriority: defaultPriority}
}

func (f *FeatureTaskFactory) CreateTask(title, description string, assigneeID int) TaskInterface {
	return &FeatureTask{
		BaseTask: BaseTask{
			id:          generateID(),
			title:       title,
			description: description,
			status:      StatusTodo,
			createdAt:   time.Now(),
			assigneeID:  assigneeID,
		},
		estimatedHours: 0,
		requirements:   []string{},
		priority:       f.defaultPriority,
	}
}

func (f *FeatureTaskFactory) GetTaskType() string {
	return "Feature"
}

func (f *FeatureTaskFactory) SetDefaultPriority(priority string) {
	f.defaultPriority = priority
}

// ResearchTaskFactory — фабрика для создания ResearchTask
type ResearchTaskFactory struct {
	defaultDeadlineDays int
}

func NewResearchTaskFactory(defaultDeadlineDays int) *ResearchTaskFactory {
	return &ResearchTaskFactory{defaultDeadlineDays: defaultDeadlineDays}
}

func (f *ResearchTaskFactory) CreateTask(title, description string, assigneeID int) TaskInterface {
	deadline := time.Now().AddDate(0, 0, f.defaultDeadlineDays)
	return &ResearchTask{
		BaseTask: BaseTask{
			id:          generateID(),
			title:       title,
			description: description,
			status:      StatusTodo,
			createdAt:   time.Now(),
			assigneeID:  assigneeID,
		},
		hypothesis: "Требуется исследование",
		sources:    []string{},
		deadline:   deadline,
	}
}

func (f *ResearchTaskFactory) GetTaskType() string {
	return "Research"
}

func (f *ResearchTaskFactory) SetDefaultDeadline(days int) {
	f.defaultDeadlineDays = days
}

// Глобальный счётчик ID
var lastID int = 0

func generateID() int {
	lastID++
	return lastID
}

// Демонстрация работы
func main() {
	fmt.Println("=== Демонстрация паттерна Factory Method ===\n")

	// Создаём фабрики
	bugFactory := NewBugTaskFactory("critical")
	featureFactory := NewFeatureTaskFactory("high")
	researchFactory := NewResearchTaskFactory(14)

	// Создаём задачи разных типов
	bug := bugFactory.CreateTask("Ошибка входа", "Пользователь не может войти", 101)
	feature := featureFactory.CreateTask("Тёмная тема", "Добавить поддержку тёмной темы", 102)
	research := researchFactory.CreateTask("Оптимизация БД", "Исследовать возможности оптимизации запросов", 103)

	// Выводим информацию
	displayTask(bug)
	displayTask(feature)
	displayTask(research)

	fmt.Println("\n=== Валидация задач ===")

	// Валидация
	if err := bug.Validate(); err != nil {
		fmt.Printf("Ошибка валидации Bug: %v\n", err)
	} else {
		fmt.Println("Bug задача валидна")
	}

	if err := feature.Validate(); err != nil {
		fmt.Printf("Ошибка валидации Feature: %v\n", err)
	} else {
		fmt.Println("Feature задача валидна")
	}

	if err := research.Validate(); err != nil {
		fmt.Printf("Ошибка валидации Research: %v\n", err)
	} else {
		fmt.Println("Research задача валидна")
	}
}

func displayTask(task TaskInterface) {
	fmt.Printf("Тип: %T\n", task)
	fmt.Printf("  ID: %d\n", task.GetID())
	fmt.Printf("  Название: %s\n", task.GetTitle())
	fmt.Printf("  Описание: %s\n", task.GetDescription())
	fmt.Printf("  Статус: %s\n", task.GetStatus())
	fmt.Printf("  Исполнитель ID: %d\n", task.GetAssigneeID())
	fmt.Println()
}
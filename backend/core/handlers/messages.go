package handlers

import "github.com/google/uuid"

type MessageFormatter struct {
	Entity string
}

func NewMessageFormatter(entity string) MessageFormatter {
	return MessageFormatter{Entity: entity}
}

func (m MessageFormatter) IndexSuccess(id uuid.UUID) string {
	if id != uuid.Nil {
		return "fetched " + m.Entity + " with id: " + id.String() + " successfully"
	}
	return "fetched " + m.Entity + " successfully"
}

func (m MessageFormatter) CreateSuccess() string {
	return "created " + m.Entity + " successfully"
}

func (m MessageFormatter) UpdateSuccess(id uuid.UUID) string {
	return "updated " + m.Entity + " with id: " + id.String() + " successfully"
}

func (m MessageFormatter) DeleteSuccess(id uuid.UUID) string {
	return "deleted " + m.Entity + " with id: " + id.String() + " successfully"
}

func (m MessageFormatter) LoginSuccess() string {
	return "successfully log in"
}

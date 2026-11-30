package domain

type QueueStatus string

const (
	QueueStatusWaiting   QueueStatus = "waiting"
	QueueStatusCalled    QueueStatus = "called"
	QueueStatusConfirmed QueueStatus = "confirmed"
	QueueStatusDelayed   QueueStatus = "delayed"
	QueueStatusSeated    QueueStatus = "seated"
	QueueStatusCancelled QueueStatus = "cancelled"
	QueueStatusNoShow    QueueStatus = "no_show"
)

type NotificationChannel string

const (
	NotificationChannelWeb      NotificationChannel = "web"
	NotificationChannelTelegram NotificationChannel = "telegram"
	NotificationChannelMax      NotificationChannel = "max"
	NotificationChannelNone     NotificationChannel = "none"
)

type TableStatus string

const (
	TableStatusFree     TableStatus = "free"
	TableStatusOccupied TableStatus = "occupied"
	TableStatusCleaning TableStatus = "cleaning"
	TableStatusReserved TableStatus = "reserved"
)

func (s TableStatus) IsValid() bool {
	switch s {
	case TableStatusFree, TableStatusOccupied, TableStatusCleaning, TableStatusReserved:
		return true
	default:
		return false
	}
}

func (s QueueStatus) IsValid() bool {
	switch s {
	case QueueStatusWaiting, QueueStatusCalled, QueueStatusConfirmed,
		QueueStatusDelayed, QueueStatusSeated, QueueStatusCancelled, QueueStatusNoShow:
		return true
	default:
		return false
	}
}

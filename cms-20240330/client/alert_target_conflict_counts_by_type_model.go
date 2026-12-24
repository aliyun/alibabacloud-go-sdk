// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictCountsByType interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRobot(v int64) *AlertTargetConflictCountsByType
	GetAlertRobot() *int64
	SetContact(v int64) *AlertTargetConflictCountsByType
	GetContact() *int64
	SetContactGroup(v int64) *AlertTargetConflictCountsByType
	GetContactGroup() *int64
	SetWebhook(v int64) *AlertTargetConflictCountsByType
	GetWebhook() *int64
}

type AlertTargetConflictCountsByType struct {
	// ALERT_ROBOT 类型的冲突对象数。
	AlertRobot *int64 `json:"alertRobot,omitempty" xml:"alertRobot,omitempty"`
	// CONTACT 类型的冲突对象数。
	Contact *int64 `json:"contact,omitempty" xml:"contact,omitempty"`
	// CONTACT_GROUP 类型的冲突对象数。
	ContactGroup *int64 `json:"contactGroup,omitempty" xml:"contactGroup,omitempty"`
	// WEBHOOK 类型的冲突对象数。
	Webhook *int64 `json:"webhook,omitempty" xml:"webhook,omitempty"`
}

func (s AlertTargetConflictCountsByType) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictCountsByType) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictCountsByType) GetAlertRobot() *int64 {
	return s.AlertRobot
}

func (s *AlertTargetConflictCountsByType) GetContact() *int64 {
	return s.Contact
}

func (s *AlertTargetConflictCountsByType) GetContactGroup() *int64 {
	return s.ContactGroup
}

func (s *AlertTargetConflictCountsByType) GetWebhook() *int64 {
	return s.Webhook
}

func (s *AlertTargetConflictCountsByType) SetAlertRobot(v int64) *AlertTargetConflictCountsByType {
	s.AlertRobot = &v
	return s
}

func (s *AlertTargetConflictCountsByType) SetContact(v int64) *AlertTargetConflictCountsByType {
	s.Contact = &v
	return s
}

func (s *AlertTargetConflictCountsByType) SetContactGroup(v int64) *AlertTargetConflictCountsByType {
	s.ContactGroup = &v
	return s
}

func (s *AlertTargetConflictCountsByType) SetWebhook(v int64) *AlertTargetConflictCountsByType {
	s.Webhook = &v
	return s
}

func (s *AlertTargetConflictCountsByType) Validate() error {
	return dara.Validate(s)
}

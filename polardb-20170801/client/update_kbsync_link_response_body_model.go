// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKBSyncLinkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetLinkId(v string) *UpdateKBSyncLinkResponseBody
	GetLinkId() *string
	SetRequestId(v string) *UpdateKBSyncLinkResponseBody
	GetRequestId() *string
	SetSelectionMode(v string) *UpdateKBSyncLinkResponseBody
	GetSelectionMode() *string
	SetSelectionRules(v string) *UpdateKBSyncLinkResponseBody
	GetSelectionRules() *string
	SetSyncSchedule(v string) *UpdateKBSyncLinkResponseBody
	GetSyncSchedule() *string
	SetTaskId(v int32) *UpdateKBSyncLinkResponseBody
	GetTaskId() *int32
}

type UpdateKBSyncLinkResponseBody struct {
	// The ID of the synchronization link.
	//
	// example:
	//
	// pkbl-xxxxx
	LinkId *string `json:"LinkId,omitempty" xml:"LinkId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EBEAA83D-1734-42E3-85E3-E25F6E******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Returns the current configuration, which does not mean that the synchronization is completed. This parameter may not be returned if it is not set.
	//
	// example:
	//
	// SELECTED
	SelectionMode *string `json:"SelectionMode,omitempty" xml:"SelectionMode,omitempty"`
	// Returns the current configuration, which does not mean that the synchronization is completed. This parameter may not be returned if it is not set.
	SelectionRules *string `json:"SelectionRules,omitempty" xml:"SelectionRules,omitempty"`
	// The schedule time of the synchronization task.
	SyncSchedule *string `json:"SyncSchedule,omitempty" xml:"SyncSchedule,omitempty"`
	// The ID of the asynchronous configuration task.
	//
	// example:
	//
	// 123456
	TaskId *int32 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpdateKBSyncLinkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateKBSyncLinkResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateKBSyncLinkResponseBody) GetLinkId() *string {
	return s.LinkId
}

func (s *UpdateKBSyncLinkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateKBSyncLinkResponseBody) GetSelectionMode() *string {
	return s.SelectionMode
}

func (s *UpdateKBSyncLinkResponseBody) GetSelectionRules() *string {
	return s.SelectionRules
}

func (s *UpdateKBSyncLinkResponseBody) GetSyncSchedule() *string {
	return s.SyncSchedule
}

func (s *UpdateKBSyncLinkResponseBody) GetTaskId() *int32 {
	return s.TaskId
}

func (s *UpdateKBSyncLinkResponseBody) SetLinkId(v string) *UpdateKBSyncLinkResponseBody {
	s.LinkId = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) SetRequestId(v string) *UpdateKBSyncLinkResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) SetSelectionMode(v string) *UpdateKBSyncLinkResponseBody {
	s.SelectionMode = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) SetSelectionRules(v string) *UpdateKBSyncLinkResponseBody {
	s.SelectionRules = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) SetSyncSchedule(v string) *UpdateKBSyncLinkResponseBody {
	s.SyncSchedule = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) SetTaskId(v int32) *UpdateKBSyncLinkResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpdateKBSyncLinkResponseBody) Validate() error {
	return dara.Validate(s)
}

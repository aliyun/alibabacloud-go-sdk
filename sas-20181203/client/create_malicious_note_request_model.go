// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMaliciousNoteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventId(v int64) *CreateMaliciousNoteRequest
	GetEventId() *int64
	SetNote(v string) *CreateMaliciousNoteRequest
	GetNote() *string
	SetResourceDirectoryAccountId(v int64) *CreateMaliciousNoteRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateMaliciousNoteRequest struct {
	// The ID of the alert event to which you want to add a note.
	//
	// >You can obtain this parameter by calling the [ListAgentlessMaliciousFiles](~~ListAgentlessMaliciousFiles~~) operation and viewing the NoteId field.
	//
	// This parameter is required.
	//
	// example:
	//
	// 80****
	EventId *int64 `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The note to add.
	//
	// This parameter is required.
	//
	// example:
	//
	// Ignore
	Note *string `json:"Note,omitempty" xml:"Note,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud accounts).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateMaliciousNoteRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMaliciousNoteRequest) GoString() string {
	return s.String()
}

func (s *CreateMaliciousNoteRequest) GetEventId() *int64 {
	return s.EventId
}

func (s *CreateMaliciousNoteRequest) GetNote() *string {
	return s.Note
}

func (s *CreateMaliciousNoteRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateMaliciousNoteRequest) SetEventId(v int64) *CreateMaliciousNoteRequest {
	s.EventId = &v
	return s
}

func (s *CreateMaliciousNoteRequest) SetNote(v string) *CreateMaliciousNoteRequest {
	s.Note = &v
	return s
}

func (s *CreateMaliciousNoteRequest) SetResourceDirectoryAccountId(v int64) *CreateMaliciousNoteRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateMaliciousNoteRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMaliciousNoteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNoteId(v int64) *DeleteMaliciousNoteRequest
	GetNoteId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteMaliciousNoteRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteMaliciousNoteRequest struct {
	// The ID of the note record.
	//
	// You can call the [ListAgentlessMaliciousFiles](~~ListAgentlessMaliciousFiles~~) operation to obtain the value of the NoteId field.
	//
	// example:
	//
	// 1
	NoteId *int64 `json:"NoteId,omitempty" xml:"NoteId,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteMaliciousNoteRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMaliciousNoteRequest) GoString() string {
	return s.String()
}

func (s *DeleteMaliciousNoteRequest) GetNoteId() *int64 {
	return s.NoteId
}

func (s *DeleteMaliciousNoteRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteMaliciousNoteRequest) SetNoteId(v int64) *DeleteMaliciousNoteRequest {
	s.NoteId = &v
	return s
}

func (s *DeleteMaliciousNoteRequest) SetResourceDirectoryAccountId(v int64) *DeleteMaliciousNoteRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteMaliciousNoteRequest) Validate() error {
	return dara.Validate(s)
}

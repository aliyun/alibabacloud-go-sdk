// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateMaliciousNoteRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageMaliciousFileList(v []*BatchCreateMaliciousNoteRequestImageMaliciousFileList) *BatchCreateMaliciousNoteRequest
	GetImageMaliciousFileList() []*BatchCreateMaliciousNoteRequestImageMaliciousFileList
	SetResourceDirectoryAccountId(v int64) *BatchCreateMaliciousNoteRequest
	GetResourceDirectoryAccountId() *int64
}

type BatchCreateMaliciousNoteRequest struct {
	// The batch list.
	ImageMaliciousFileList []*BatchCreateMaliciousNoteRequestImageMaliciousFileList `json:"ImageMaliciousFileList,omitempty" xml:"ImageMaliciousFileList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s BatchCreateMaliciousNoteRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateMaliciousNoteRequest) GoString() string {
	return s.String()
}

func (s *BatchCreateMaliciousNoteRequest) GetImageMaliciousFileList() []*BatchCreateMaliciousNoteRequestImageMaliciousFileList {
	return s.ImageMaliciousFileList
}

func (s *BatchCreateMaliciousNoteRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *BatchCreateMaliciousNoteRequest) SetImageMaliciousFileList(v []*BatchCreateMaliciousNoteRequestImageMaliciousFileList) *BatchCreateMaliciousNoteRequest {
	s.ImageMaliciousFileList = v
	return s
}

func (s *BatchCreateMaliciousNoteRequest) SetResourceDirectoryAccountId(v int64) *BatchCreateMaliciousNoteRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *BatchCreateMaliciousNoteRequest) Validate() error {
	if s.ImageMaliciousFileList != nil {
		for _, item := range s.ImageMaliciousFileList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchCreateMaliciousNoteRequestImageMaliciousFileList struct {
	// The ID of the alert. You can call the [DescribeSuspEvents](~~DescribeSuspEvents~~) operation to query the ID.
	//
	// example:
	//
	// 1
	EventId *int64 `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The note.
	//
	// example:
	//
	// Malware sample
	Note *string `json:"Note,omitempty" xml:"Note,omitempty"`
}

func (s BatchCreateMaliciousNoteRequestImageMaliciousFileList) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateMaliciousNoteRequestImageMaliciousFileList) GoString() string {
	return s.String()
}

func (s *BatchCreateMaliciousNoteRequestImageMaliciousFileList) GetEventId() *int64 {
	return s.EventId
}

func (s *BatchCreateMaliciousNoteRequestImageMaliciousFileList) GetNote() *string {
	return s.Note
}

func (s *BatchCreateMaliciousNoteRequestImageMaliciousFileList) SetEventId(v int64) *BatchCreateMaliciousNoteRequestImageMaliciousFileList {
	s.EventId = &v
	return s
}

func (s *BatchCreateMaliciousNoteRequestImageMaliciousFileList) SetNote(v string) *BatchCreateMaliciousNoteRequestImageMaliciousFileList {
	s.Note = &v
	return s
}

func (s *BatchCreateMaliciousNoteRequestImageMaliciousFileList) Validate() error {
	return dara.Validate(s)
}

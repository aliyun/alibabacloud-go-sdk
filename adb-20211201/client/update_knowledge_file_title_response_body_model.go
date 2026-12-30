// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeFileTitleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateKnowledgeFileTitleResponseBodyData) *UpdateKnowledgeFileTitleResponseBody
	GetData() *UpdateKnowledgeFileTitleResponseBodyData
	SetRequestId(v string) *UpdateKnowledgeFileTitleResponseBody
	GetRequestId() *string
}

type UpdateKnowledgeFileTitleResponseBody struct {
	// The returned data.
	Data *UpdateKnowledgeFileTitleResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateKnowledgeFileTitleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeFileTitleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeFileTitleResponseBody) GetData() *UpdateKnowledgeFileTitleResponseBodyData {
	return s.Data
}

func (s *UpdateKnowledgeFileTitleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateKnowledgeFileTitleResponseBody) SetData(v *UpdateKnowledgeFileTitleResponseBodyData) *UpdateKnowledgeFileTitleResponseBody {
	s.Data = v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBody) SetRequestId(v string) *UpdateKnowledgeFileTitleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeFileTitleResponseBodyData struct {
	// The file ID.
	//
	// example:
	//
	// 123
	FileId *string `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The processing message or error description.
	//
	// example:
	//
	// The file title has been updated
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Indicates whether the title update is completed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The logical file title that takes effect after the update.
	//
	// example:
	//
	// Legend game delivery details
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateKnowledgeFileTitleResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeFileTitleResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) GetFileId() *string {
	return s.FileId
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) GetMessage() *string {
	return s.Message
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) SetFileId(v string) *UpdateKnowledgeFileTitleResponseBodyData {
	s.FileId = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) SetMessage(v string) *UpdateKnowledgeFileTitleResponseBodyData {
	s.Message = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) SetSuccess(v bool) *UpdateKnowledgeFileTitleResponseBodyData {
	s.Success = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) SetTitle(v string) *UpdateKnowledgeFileTitleResponseBodyData {
	s.Title = &v
	return s
}

func (s *UpdateKnowledgeFileTitleResponseBodyData) Validate() error {
	return dara.Validate(s)
}

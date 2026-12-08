// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAgentSessionResponseBodyData) *GetAgentSessionResponseBody
	GetData() *GetAgentSessionResponseBodyData
	SetRequestId(v string) *GetAgentSessionResponseBody
	GetRequestId() *string
}

type GetAgentSessionResponseBody struct {
	// The session details.
	Data *GetAgentSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentSessionResponseBody) GetData() *GetAgentSessionResponseBodyData {
	return s.Data
}

func (s *GetAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentSessionResponseBody) SetData(v *GetAgentSessionResponseBodyData) *GetAgentSessionResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentSessionResponseBody) SetRequestId(v string) *GetAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionResponseBodyData struct {
	// The archiving time in epoch seconds. A value of 0 indicates that the session is not archived.
	//
	// example:
	//
	// 0
	ArchivedTime *int64 `json:"ArchivedTime,omitempty" xml:"ArchivedTime,omitempty"`
	// The creation time in epoch seconds.
	//
	// example:
	//
	// 1764835200
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The last message time in epoch seconds.
	//
	// example:
	//
	// 1764835200
	LastMessageTime *int64 `json:"LastMessageTime,omitempty" xml:"LastMessageTime,omitempty"`
	// The session ID.
	//
	// example:
	//
	// sess_00***i62s
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// The session title.
	//
	// example:
	//
	// ECS file **	- consultation
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s GetAgentSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentSessionResponseBodyData) GetArchivedTime() *int64 {
	return s.ArchivedTime
}

func (s *GetAgentSessionResponseBodyData) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *GetAgentSessionResponseBodyData) GetLastMessageTime() *int64 {
	return s.LastMessageTime
}

func (s *GetAgentSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *GetAgentSessionResponseBodyData) GetTitle() *string {
	return s.Title
}

func (s *GetAgentSessionResponseBodyData) SetArchivedTime(v int64) *GetAgentSessionResponseBodyData {
	s.ArchivedTime = &v
	return s
}

func (s *GetAgentSessionResponseBodyData) SetCreatedTime(v int64) *GetAgentSessionResponseBodyData {
	s.CreatedTime = &v
	return s
}

func (s *GetAgentSessionResponseBodyData) SetLastMessageTime(v int64) *GetAgentSessionResponseBodyData {
	s.LastMessageTime = &v
	return s
}

func (s *GetAgentSessionResponseBodyData) SetSessionId(v string) *GetAgentSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *GetAgentSessionResponseBodyData) SetTitle(v string) *GetAgentSessionResponseBodyData {
	s.Title = &v
	return s
}

func (s *GetAgentSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}

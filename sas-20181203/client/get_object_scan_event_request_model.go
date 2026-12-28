// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObjectScanEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventId(v string) *GetObjectScanEventRequest
	GetEventId() *string
	SetLang(v string) *GetObjectScanEventRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetObjectScanEventRequest
	GetResourceDirectoryAccountId() *int64
}

type GetObjectScanEventRequest struct {
	// The event ID.
	//
	// example:
	//
	// 81****
	EventId *string `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetObjectScanEventRequest) String() string {
	return dara.Prettify(s)
}

func (s GetObjectScanEventRequest) GoString() string {
	return s.String()
}

func (s *GetObjectScanEventRequest) GetEventId() *string {
	return s.EventId
}

func (s *GetObjectScanEventRequest) GetLang() *string {
	return s.Lang
}

func (s *GetObjectScanEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetObjectScanEventRequest) SetEventId(v string) *GetObjectScanEventRequest {
	s.EventId = &v
	return s
}

func (s *GetObjectScanEventRequest) SetLang(v string) *GetObjectScanEventRequest {
	s.Lang = &v
	return s
}

func (s *GetObjectScanEventRequest) SetResourceDirectoryAccountId(v int64) *GetObjectScanEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetObjectScanEventRequest) Validate() error {
	return dara.Validate(s)
}

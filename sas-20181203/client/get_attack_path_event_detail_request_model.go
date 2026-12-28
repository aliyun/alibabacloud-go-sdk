// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAttackPathEventDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventId(v int64) *GetAttackPathEventDetailRequest
	GetEventId() *int64
	SetEventSource(v string) *GetAttackPathEventDetailRequest
	GetEventSource() *string
	SetLang(v string) *GetAttackPathEventDetailRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetAttackPathEventDetailRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAttackPathEventDetailRequest struct {
	// The event ID.
	//
	// > You can call the [ListAttackPathEvent](~~ListAttackPathEvent~~) operation to query the event ID.
	//
	// > Note: This parameter is actually required. If it is not provided, the API returns InvalidParam (HTTP 400) with the error message "The parameter EventId should not be null".
	//
	// example:
	//
	// 123
	EventId *int64 `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The data source. Default value: **default**. Valid values:
	//
	// - **caasm**: Attack surface.
	//
	// - **default**: Attack path.
	//
	// example:
	//
	// default
	EventSource *string `json:"EventSource,omitempty" xml:"EventSource,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAttackPathEventDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAttackPathEventDetailRequest) GoString() string {
	return s.String()
}

func (s *GetAttackPathEventDetailRequest) GetEventId() *int64 {
	return s.EventId
}

func (s *GetAttackPathEventDetailRequest) GetEventSource() *string {
	return s.EventSource
}

func (s *GetAttackPathEventDetailRequest) GetLang() *string {
	return s.Lang
}

func (s *GetAttackPathEventDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAttackPathEventDetailRequest) SetEventId(v int64) *GetAttackPathEventDetailRequest {
	s.EventId = &v
	return s
}

func (s *GetAttackPathEventDetailRequest) SetEventSource(v string) *GetAttackPathEventDetailRequest {
	s.EventSource = &v
	return s
}

func (s *GetAttackPathEventDetailRequest) SetLang(v string) *GetAttackPathEventDetailRequest {
	s.Lang = &v
	return s
}

func (s *GetAttackPathEventDetailRequest) SetResourceDirectoryAccountId(v int64) *GetAttackPathEventDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAttackPathEventDetailRequest) Validate() error {
	return dara.Validate(s)
}

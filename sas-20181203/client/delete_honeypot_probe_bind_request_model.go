// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteHoneypotProbeBindRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBindId(v string) *DeleteHoneypotProbeBindRequest
	GetBindId() *string
	SetLang(v string) *DeleteHoneypotProbeBindRequest
	GetLang() *string
	SetProbeId(v string) *DeleteHoneypotProbeBindRequest
	GetProbeId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteHoneypotProbeBindRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteHoneypotProbeBindRequest struct {
	// The unique ID of the service binding record.
	//
	// example:
	//
	// aa20815f-f0f3-4e3b-8e13-55771742****
	BindId *string `json:"BindId,omitempty" xml:"BindId,omitempty"`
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
	// The probe ID.
	//
	// You can invoke the [ListHoneypotProbe](~~ListHoneypotProbe~~) operation to obtain this parameter.
	//
	// Note: This parameter is required. If you do not specify this parameter, the API returns an InvalidParam fault (HTTP 400) with the error message "The parameter probeId should not be null".
	//
	// example:
	//
	// aa234650-cfcf-4e25-b61f-c58f603f****
	ProbeId *string `json:"ProbeId,omitempty" xml:"ProbeId,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteHoneypotProbeBindRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteHoneypotProbeBindRequest) GoString() string {
	return s.String()
}

func (s *DeleteHoneypotProbeBindRequest) GetBindId() *string {
	return s.BindId
}

func (s *DeleteHoneypotProbeBindRequest) GetLang() *string {
	return s.Lang
}

func (s *DeleteHoneypotProbeBindRequest) GetProbeId() *string {
	return s.ProbeId
}

func (s *DeleteHoneypotProbeBindRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteHoneypotProbeBindRequest) SetBindId(v string) *DeleteHoneypotProbeBindRequest {
	s.BindId = &v
	return s
}

func (s *DeleteHoneypotProbeBindRequest) SetLang(v string) *DeleteHoneypotProbeBindRequest {
	s.Lang = &v
	return s
}

func (s *DeleteHoneypotProbeBindRequest) SetProbeId(v string) *DeleteHoneypotProbeBindRequest {
	s.ProbeId = &v
	return s
}

func (s *DeleteHoneypotProbeBindRequest) SetResourceDirectoryAccountId(v int64) *DeleteHoneypotProbeBindRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteHoneypotProbeBindRequest) Validate() error {
	return dara.Validate(s)
}

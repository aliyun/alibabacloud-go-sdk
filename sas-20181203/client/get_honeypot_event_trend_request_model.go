// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHoneypotEventTrendRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTimeStamp(v int64) *GetHoneypotEventTrendRequest
	GetEndTimeStamp() *int64
	SetLang(v string) *GetHoneypotEventTrendRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetHoneypotEventTrendRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevelList(v []*string) *GetHoneypotEventTrendRequest
	GetRiskLevelList() []*string
	SetSrcIp(v string) *GetHoneypotEventTrendRequest
	GetSrcIp() *string
	SetStartTimeStamp(v int64) *GetHoneypotEventTrendRequest
	GetStartTimeStamp() *int64
}

type GetHoneypotEventTrendRequest struct {
	// The end time in timestamp format.
	//
	// example:
	//
	// 1687831329169
	EndTimeStamp *int64 `json:"EndTimeStamp,omitempty" xml:"EndTimeStamp,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of risk levels.
	RiskLevelList []*string `json:"RiskLevelList,omitempty" xml:"RiskLevelList,omitempty" type:"Repeated"`
	// The IP address of the attack source.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.91.254.***
	SrcIp *string `json:"SrcIp,omitempty" xml:"SrcIp,omitempty"`
	// The start time in timestamp format.
	//
	// example:
	//
	// 1683516557757
	StartTimeStamp *int64 `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
}

func (s GetHoneypotEventTrendRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHoneypotEventTrendRequest) GoString() string {
	return s.String()
}

func (s *GetHoneypotEventTrendRequest) GetEndTimeStamp() *int64 {
	return s.EndTimeStamp
}

func (s *GetHoneypotEventTrendRequest) GetLang() *string {
	return s.Lang
}

func (s *GetHoneypotEventTrendRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetHoneypotEventTrendRequest) GetRiskLevelList() []*string {
	return s.RiskLevelList
}

func (s *GetHoneypotEventTrendRequest) GetSrcIp() *string {
	return s.SrcIp
}

func (s *GetHoneypotEventTrendRequest) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *GetHoneypotEventTrendRequest) SetEndTimeStamp(v int64) *GetHoneypotEventTrendRequest {
	s.EndTimeStamp = &v
	return s
}

func (s *GetHoneypotEventTrendRequest) SetLang(v string) *GetHoneypotEventTrendRequest {
	s.Lang = &v
	return s
}

func (s *GetHoneypotEventTrendRequest) SetResourceDirectoryAccountId(v int64) *GetHoneypotEventTrendRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetHoneypotEventTrendRequest) SetRiskLevelList(v []*string) *GetHoneypotEventTrendRequest {
	s.RiskLevelList = v
	return s
}

func (s *GetHoneypotEventTrendRequest) SetSrcIp(v string) *GetHoneypotEventTrendRequest {
	s.SrcIp = &v
	return s
}

func (s *GetHoneypotEventTrendRequest) SetStartTimeStamp(v int64) *GetHoneypotEventTrendRequest {
	s.StartTimeStamp = &v
	return s
}

func (s *GetHoneypotEventTrendRequest) Validate() error {
	return dara.Validate(s)
}

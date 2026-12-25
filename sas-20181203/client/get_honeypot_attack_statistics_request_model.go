// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHoneypotAttackStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *GetHoneypotAttackStatisticsRequest
	GetCurrentPage() *int32
	SetEndTimeStamp(v int64) *GetHoneypotAttackStatisticsRequest
	GetEndTimeStamp() *int64
	SetLang(v string) *GetHoneypotAttackStatisticsRequest
	GetLang() *string
	SetPageSize(v int32) *GetHoneypotAttackStatisticsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *GetHoneypotAttackStatisticsRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevelList(v []*string) *GetHoneypotAttackStatisticsRequest
	GetRiskLevelList() []*string
	SetSrcIp(v string) *GetHoneypotAttackStatisticsRequest
	GetSrcIp() *string
	SetStartTimeStamp(v int64) *GetHoneypotAttackStatisticsRequest
	GetStartTimeStamp() *int64
	SetStatisticsType(v string) *GetHoneypotAttackStatisticsRequest
	GetStatisticsType() *string
}

type GetHoneypotAttackStatisticsRequest struct {
	// The page number of the returned page. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1675058931215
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
	// The maximum number of entries to return on each page during paging. In a paged query, the default number of entries per page is 20. If the PageSize parameter is left empty, 20 entries are returned by default. We recommend that you specify a value for the PageSize parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of risk levels.
	RiskLevelList []*string `json:"RiskLevelList,omitempty" xml:"RiskLevelList,omitempty" type:"Repeated"`
	// The source IP address of the attack.
	//
	// This parameter is required.
	//
	// example:
	//
	// 47.92.139.**
	SrcIp *string `json:"SrcIp,omitempty" xml:"SrcIp,omitempty"`
	// The start time. The value is a UNIX timestamp.
	//
	// example:
	//
	// 1681624877761
	StartTimeStamp *int64 `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
	// The type of statistics information for the attack source. Valid values:
	//
	// - **TOP_ATTACKED_AGENT**: The top 5 probes by number of attacks.
	//
	// - **TOP_ATTACKED_IP**: The top 5 IP addresses by number of attacks.
	//
	// - **ATTACK_EVENT_TYPE**: The intrusion event type.
	//
	// - **ATTACK_HONEYPOT_TYPE**: The type of the compromised honeypot.
	//
	// This parameter is required.
	//
	// example:
	//
	// TOP_ATTACKED_IP
	StatisticsType *string `json:"StatisticsType,omitempty" xml:"StatisticsType,omitempty"`
}

func (s GetHoneypotAttackStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetHoneypotAttackStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetHoneypotAttackStatisticsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *GetHoneypotAttackStatisticsRequest) GetEndTimeStamp() *int64 {
	return s.EndTimeStamp
}

func (s *GetHoneypotAttackStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *GetHoneypotAttackStatisticsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetHoneypotAttackStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetHoneypotAttackStatisticsRequest) GetRiskLevelList() []*string {
	return s.RiskLevelList
}

func (s *GetHoneypotAttackStatisticsRequest) GetSrcIp() *string {
	return s.SrcIp
}

func (s *GetHoneypotAttackStatisticsRequest) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *GetHoneypotAttackStatisticsRequest) GetStatisticsType() *string {
	return s.StatisticsType
}

func (s *GetHoneypotAttackStatisticsRequest) SetCurrentPage(v int32) *GetHoneypotAttackStatisticsRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetEndTimeStamp(v int64) *GetHoneypotAttackStatisticsRequest {
	s.EndTimeStamp = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetLang(v string) *GetHoneypotAttackStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetPageSize(v int32) *GetHoneypotAttackStatisticsRequest {
	s.PageSize = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetResourceDirectoryAccountId(v int64) *GetHoneypotAttackStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetRiskLevelList(v []*string) *GetHoneypotAttackStatisticsRequest {
	s.RiskLevelList = v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetSrcIp(v string) *GetHoneypotAttackStatisticsRequest {
	s.SrcIp = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetStartTimeStamp(v int64) *GetHoneypotAttackStatisticsRequest {
	s.StartTimeStamp = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) SetStatisticsType(v string) *GetHoneypotAttackStatisticsRequest {
	s.StatisticsType = &v
	return s
}

func (s *GetHoneypotAttackStatisticsRequest) Validate() error {
	return dara.Validate(s)
}

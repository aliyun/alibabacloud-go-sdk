// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGraph4InvestigationOnlineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnomalyId(v string) *DescribeGraph4InvestigationOnlineRequest
	GetAnomalyId() *string
	SetAnomalyUuid(v string) *DescribeGraph4InvestigationOnlineRequest
	GetAnomalyUuid() *string
	SetLang(v string) *DescribeGraph4InvestigationOnlineRequest
	GetLang() *string
	SetNamespace(v string) *DescribeGraph4InvestigationOnlineRequest
	GetNamespace() *string
	SetResourceDirectoryAccountId(v int64) *DescribeGraph4InvestigationOnlineRequest
	GetResourceDirectoryAccountId() *int64
	SetVertexId(v string) *DescribeGraph4InvestigationOnlineRequest
	GetVertexId() *string
}

type DescribeGraph4InvestigationOnlineRequest struct {
	// The ID of the alert event. You can call the [DescribeSuspEvents](~~DescribeSuspEvents~~) operation to obtain the alert event ID. The value path is data.SuspEvents[index].UniqueInfo.
	//
	// This parameter is required. If this parameter is not specified, the API returns error code -101.
	//
	// example:
	//
	// 786fc80896b25422b5324cb6e57bxxxx
	AnomalyId *string `json:"AnomalyId,omitempty" xml:"AnomalyId,omitempty"`
	// The UUID of the asset associated with the alert event. You can call the [DescribeSuspEvents](~~DescribeSuspEvents~~) operation to obtain the asset UUID. The value path is data.SuspEvents[index].Uuid.
	//
	// This parameter is required. If this parameter is not specified, the API returns error code -101.
	//
	// example:
	//
	// 3502e4b0-f362-4059-84a2-f47fa2b5exxx
	AnomalyUuid *string `json:"AnomalyUuid,omitempty" xml:"AnomalyUuid,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The namespace of the graph. Set the value to hundun_dc_online.
	//
	// This parameter is required.
	//
	// example:
	//
	// hundun_dc_online
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the vertex. You do not need to specify this parameter.
	//
	// example:
	//
	// 29872354f741b1b044b8a9b4e2ab****
	VertexId *string `json:"VertexId,omitempty" xml:"VertexId,omitempty"`
}

func (s DescribeGraph4InvestigationOnlineRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGraph4InvestigationOnlineRequest) GoString() string {
	return s.String()
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetAnomalyId() *string {
	return s.AnomalyId
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetAnomalyUuid() *string {
	return s.AnomalyUuid
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeGraph4InvestigationOnlineRequest) GetVertexId() *string {
	return s.VertexId
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetAnomalyId(v string) *DescribeGraph4InvestigationOnlineRequest {
	s.AnomalyId = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetAnomalyUuid(v string) *DescribeGraph4InvestigationOnlineRequest {
	s.AnomalyUuid = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetLang(v string) *DescribeGraph4InvestigationOnlineRequest {
	s.Lang = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetNamespace(v string) *DescribeGraph4InvestigationOnlineRequest {
	s.Namespace = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetResourceDirectoryAccountId(v int64) *DescribeGraph4InvestigationOnlineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) SetVertexId(v string) *DescribeGraph4InvestigationOnlineRequest {
	s.VertexId = &v
	return s
}

func (s *DescribeGraph4InvestigationOnlineRequest) Validate() error {
	return dara.Validate(s)
}

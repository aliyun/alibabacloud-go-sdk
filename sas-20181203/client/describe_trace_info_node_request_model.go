// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTraceInfoNodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventName(v string) *DescribeTraceInfoNodeRequest
	GetEventName() *string
	SetFrom(v string) *DescribeTraceInfoNodeRequest
	GetFrom() *string
	SetIncidentTime(v int64) *DescribeTraceInfoNodeRequest
	GetIncidentTime() *int64
	SetLang(v string) *DescribeTraceInfoNodeRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeTraceInfoNodeRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeTraceInfoNodeRequest
	GetSourceIp() *string
	SetType(v string) *DescribeTraceInfoNodeRequest
	GetType() *string
	SetUuid(v string) *DescribeTraceInfoNodeRequest
	GetUuid() *string
	SetVertexId(v string) *DescribeTraceInfoNodeRequest
	GetVertexId() *string
}

type DescribeTraceInfoNodeRequest struct {
	// The name of the event.
	//
	// > For more information about how to obtain this parameter, see [DescribeSuspEvents](~~DescribeSuspEvents~~).
	//
	// example:
	//
	// WEBSHELL
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The identifier of the request source. Set the value to sas.
	//
	// This parameter is required.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The time when the event was first detected. The value is a UNIX timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1635978934000
	IncidentTime *int64 `json:"IncidentTime,omitempty" xml:"IncidentTime,omitempty"`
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
	// The ID of the member account (Alibaba Cloud account) in the resource directory.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
	//
	// example:
	//
	// 127.0.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The vertex type. You can obtain the value by calling the [DescribeTraceInfoDetail](~~DescribeTraceInfoDetail~~) operation. Valid values include **SAS_ASSET**: server asset. In this case, VertexId is the UUID of the server, which can be obtained by calling the DescribeCloudCenterInstances operation. If no security events exist in the account, you can obtain VertexId by calling the DescribeCloudCenterInstances operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// SAS_ASSET
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The UUID of the server to query. You can obtain the value by calling the [DescribeSuspEvents](~~DescribeSuspEvents~~) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6f346617-eef9-45e6-b6d1-946xxxxxxxx
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The vertex ID.
	//
	// If Type is set to SAS_ASSET, specify the UUID of the server and ensure that it is consistent with the Uuid parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 03da4e2350a3eb50cd25a18cexxxxxxx
	VertexId *string `json:"VertexId,omitempty" xml:"VertexId,omitempty"`
}

func (s DescribeTraceInfoNodeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTraceInfoNodeRequest) GoString() string {
	return s.String()
}

func (s *DescribeTraceInfoNodeRequest) GetEventName() *string {
	return s.EventName
}

func (s *DescribeTraceInfoNodeRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeTraceInfoNodeRequest) GetIncidentTime() *int64 {
	return s.IncidentTime
}

func (s *DescribeTraceInfoNodeRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeTraceInfoNodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeTraceInfoNodeRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeTraceInfoNodeRequest) GetType() *string {
	return s.Type
}

func (s *DescribeTraceInfoNodeRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeTraceInfoNodeRequest) GetVertexId() *string {
	return s.VertexId
}

func (s *DescribeTraceInfoNodeRequest) SetEventName(v string) *DescribeTraceInfoNodeRequest {
	s.EventName = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetFrom(v string) *DescribeTraceInfoNodeRequest {
	s.From = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetIncidentTime(v int64) *DescribeTraceInfoNodeRequest {
	s.IncidentTime = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetLang(v string) *DescribeTraceInfoNodeRequest {
	s.Lang = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetResourceDirectoryAccountId(v int64) *DescribeTraceInfoNodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetSourceIp(v string) *DescribeTraceInfoNodeRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetType(v string) *DescribeTraceInfoNodeRequest {
	s.Type = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetUuid(v string) *DescribeTraceInfoNodeRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) SetVertexId(v string) *DescribeTraceInfoNodeRequest {
	s.VertexId = &v
	return s
}

func (s *DescribeTraceInfoNodeRequest) Validate() error {
	return dara.Validate(s)
}

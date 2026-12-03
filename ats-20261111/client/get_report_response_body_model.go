// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetReportResponseBodyData) *GetReportResponseBody
	GetData() *GetReportResponseBodyData
	SetRequestId(v string) *GetReportResponseBody
	GetRequestId() *string
}

type GetReportResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetReportResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetReportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetReportResponseBody) GoString() string {
	return s.String()
}

func (s *GetReportResponseBody) GetData() *GetReportResponseBodyData {
	return s.Data
}

func (s *GetReportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetReportResponseBody) SetData(v *GetReportResponseBodyData) *GetReportResponseBody {
	s.Data = v
	return s
}

func (s *GetReportResponseBody) SetRequestId(v string) *GetReportResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetReportResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetReportResponseBodyData struct {
	// 可用性。
	//
	// This parameter is required.
	//
	// example:
	//
	// available
	Availability *string `json:"Availability,omitempty" xml:"Availability,omitempty"`
	// 引用内容的摘要，用于核对所引用的版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// b852c87ce9332466257a5514f3955783ab51372e707a6da8026cd14e8c865d9c
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// 查询报告使用的业务数据，按该操作的请求结构传入。
	Payload map[string]interface{} `json:"Payload,omitempty" xml:"Payload,omitempty"`
	// 发布时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	PublishedAt *string `json:"PublishedAt,omitempty" xml:"PublishedAt,omitempty"`
	// 用于识别不可用或失败原因的代码。
	//
	// example:
	//
	// ResourceNotFound
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// 报告 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// dd16db5f-5870-5714-ba84-04815d924c4b
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// 报告类型。
	//
	// example:
	//
	// execution
	ReportType *string `json:"ReportType,omitempty" xml:"ReportType,omitempty"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 结构版本。
	//
	// example:
	//
	// 1
	SchemaVersion *int64 `json:"SchemaVersion,omitempty" xml:"SchemaVersion,omitempty"`
	// 任务引用。
	//
	// This parameter is required.
	TaskRef *GetReportResponseBodyDataTaskRef `json:"TaskRef,omitempty" xml:"TaskRef,omitempty" type:"Struct"`
}

func (s GetReportResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetReportResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetReportResponseBodyData) GetAvailability() *string {
	return s.Availability
}

func (s *GetReportResponseBodyData) GetDigest() *string {
	return s.Digest
}

func (s *GetReportResponseBodyData) GetPayload() map[string]interface{} {
	return s.Payload
}

func (s *GetReportResponseBodyData) GetPublishedAt() *string {
	return s.PublishedAt
}

func (s *GetReportResponseBodyData) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetReportResponseBodyData) GetReportId() *string {
	return s.ReportId
}

func (s *GetReportResponseBodyData) GetReportType() *string {
	return s.ReportType
}

func (s *GetReportResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetReportResponseBodyData) GetSchemaVersion() *int64 {
	return s.SchemaVersion
}

func (s *GetReportResponseBodyData) GetTaskRef() *GetReportResponseBodyDataTaskRef {
	return s.TaskRef
}

func (s *GetReportResponseBodyData) SetAvailability(v string) *GetReportResponseBodyData {
	s.Availability = &v
	return s
}

func (s *GetReportResponseBodyData) SetDigest(v string) *GetReportResponseBodyData {
	s.Digest = &v
	return s
}

func (s *GetReportResponseBodyData) SetPayload(v map[string]interface{}) *GetReportResponseBodyData {
	s.Payload = v
	return s
}

func (s *GetReportResponseBodyData) SetPublishedAt(v string) *GetReportResponseBodyData {
	s.PublishedAt = &v
	return s
}

func (s *GetReportResponseBodyData) SetReasonCode(v string) *GetReportResponseBodyData {
	s.ReasonCode = &v
	return s
}

func (s *GetReportResponseBodyData) SetReportId(v string) *GetReportResponseBodyData {
	s.ReportId = &v
	return s
}

func (s *GetReportResponseBodyData) SetReportType(v string) *GetReportResponseBodyData {
	s.ReportType = &v
	return s
}

func (s *GetReportResponseBodyData) SetRevision(v int64) *GetReportResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetReportResponseBodyData) SetSchemaVersion(v int64) *GetReportResponseBodyData {
	s.SchemaVersion = &v
	return s
}

func (s *GetReportResponseBodyData) SetTaskRef(v *GetReportResponseBodyDataTaskRef) *GetReportResponseBodyData {
	s.TaskRef = v
	return s
}

func (s *GetReportResponseBodyData) Validate() error {
	if s.TaskRef != nil {
		if err := s.TaskRef.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetReportResponseBodyDataTaskRef struct {
	// 业务任务 ID。
	//
	// example:
	//
	// 63921e09-38ec-515f-b50f-7c914f1f10e0
	BusinessTaskId *string `json:"BusinessTaskId,omitempty" xml:"BusinessTaskId,omitempty"`
	// 对话 ID。
	//
	// example:
	//
	// f82b63b0-3703-54e8-9fde-1b967ef09b8e
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 类型。
	//
	// This parameter is required.
	//
	// example:
	//
	// testing_task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetReportResponseBodyDataTaskRef) String() string {
	return dara.Prettify(s)
}

func (s GetReportResponseBodyDataTaskRef) GoString() string {
	return s.String()
}

func (s *GetReportResponseBodyDataTaskRef) GetBusinessTaskId() *string {
	return s.BusinessTaskId
}

func (s *GetReportResponseBodyDataTaskRef) GetConversationId() *string {
	return s.ConversationId
}

func (s *GetReportResponseBodyDataTaskRef) GetId() *string {
	return s.Id
}

func (s *GetReportResponseBodyDataTaskRef) GetType() *string {
	return s.Type
}

func (s *GetReportResponseBodyDataTaskRef) SetBusinessTaskId(v string) *GetReportResponseBodyDataTaskRef {
	s.BusinessTaskId = &v
	return s
}

func (s *GetReportResponseBodyDataTaskRef) SetConversationId(v string) *GetReportResponseBodyDataTaskRef {
	s.ConversationId = &v
	return s
}

func (s *GetReportResponseBodyDataTaskRef) SetId(v string) *GetReportResponseBodyDataTaskRef {
	s.Id = &v
	return s
}

func (s *GetReportResponseBodyDataTaskRef) SetType(v string) *GetReportResponseBodyDataTaskRef {
	s.Type = &v
	return s
}

func (s *GetReportResponseBodyDataTaskRef) Validate() error {
	return dara.Validate(s)
}

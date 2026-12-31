// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iComparePipelineVersionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ComparePipelineVersionsResponseBody
	GetCode() *string
	SetData(v *ComparePipelineVersionsResponseBodyData) *ComparePipelineVersionsResponseBody
	GetData() *ComparePipelineVersionsResponseBodyData
	SetHttpStatusCode(v int32) *ComparePipelineVersionsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ComparePipelineVersionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ComparePipelineVersionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ComparePipelineVersionsResponseBody
	GetSuccess() *bool
}

type ComparePipelineVersionsResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The version snapshots and comparison results.
	Data *ComparePipelineVersionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// Invalid parameter
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ComparePipelineVersionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsResponseBody) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ComparePipelineVersionsResponseBody) GetData() *ComparePipelineVersionsResponseBodyData {
	return s.Data
}

func (s *ComparePipelineVersionsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ComparePipelineVersionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ComparePipelineVersionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ComparePipelineVersionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ComparePipelineVersionsResponseBody) SetCode(v string) *ComparePipelineVersionsResponseBody {
	s.Code = &v
	return s
}

func (s *ComparePipelineVersionsResponseBody) SetData(v *ComparePipelineVersionsResponseBodyData) *ComparePipelineVersionsResponseBody {
	s.Data = v
	return s
}

func (s *ComparePipelineVersionsResponseBody) SetHttpStatusCode(v int32) *ComparePipelineVersionsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ComparePipelineVersionsResponseBody) SetMessage(v string) *ComparePipelineVersionsResponseBody {
	s.Message = &v
	return s
}

func (s *ComparePipelineVersionsResponseBody) SetRequestId(v string) *ComparePipelineVersionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ComparePipelineVersionsResponseBody) SetSuccess(v bool) *ComparePipelineVersionsResponseBody {
	s.Success = &v
	return s
}

func (s *ComparePipelineVersionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ComparePipelineVersionsResponseBodyData struct {
	// Indicates whether the basic information is consistent. A value of true indicates that the basic information is consistent. A value of false indicates that differences exist.
	//
	// example:
	//
	// true
	BasicInfoEqual *bool `json:"BasicInfoEqual,omitempty" xml:"BasicInfoEqual,omitempty"`
	// The left snapshot.
	Left *ComparePipelineVersionsResponseBodyDataLeft `json:"Left,omitempty" xml:"Left,omitempty" type:"Struct"`
	// Indicates whether the pipeline configuration is consistent. A value of true indicates that the pipeline configuration is consistent. A value of false indicates that differences exist.
	//
	// example:
	//
	// true
	PipelineConfigEqual *bool `json:"PipelineConfigEqual,omitempty" xml:"PipelineConfigEqual,omitempty"`
	// The right snapshot.
	Right *ComparePipelineVersionsResponseBodyDataRight `json:"Right,omitempty" xml:"Right,omitempty" type:"Struct"`
	// Indicates whether the scheduling configuration is consistent. A value of true indicates that the scheduling configuration is consistent. A value of false indicates that differences exist.
	//
	// example:
	//
	// false
	ScheduleConfigEqual *bool `json:"ScheduleConfigEqual,omitempty" xml:"ScheduleConfigEqual,omitempty"`
}

func (s ComparePipelineVersionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsResponseBodyData) GetBasicInfoEqual() *bool {
	return s.BasicInfoEqual
}

func (s *ComparePipelineVersionsResponseBodyData) GetLeft() *ComparePipelineVersionsResponseBodyDataLeft {
	return s.Left
}

func (s *ComparePipelineVersionsResponseBodyData) GetPipelineConfigEqual() *bool {
	return s.PipelineConfigEqual
}

func (s *ComparePipelineVersionsResponseBodyData) GetRight() *ComparePipelineVersionsResponseBodyDataRight {
	return s.Right
}

func (s *ComparePipelineVersionsResponseBodyData) GetScheduleConfigEqual() *bool {
	return s.ScheduleConfigEqual
}

func (s *ComparePipelineVersionsResponseBodyData) SetBasicInfoEqual(v bool) *ComparePipelineVersionsResponseBodyData {
	s.BasicInfoEqual = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyData) SetLeft(v *ComparePipelineVersionsResponseBodyDataLeft) *ComparePipelineVersionsResponseBodyData {
	s.Left = v
	return s
}

func (s *ComparePipelineVersionsResponseBodyData) SetPipelineConfigEqual(v bool) *ComparePipelineVersionsResponseBodyData {
	s.PipelineConfigEqual = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyData) SetRight(v *ComparePipelineVersionsResponseBodyDataRight) *ComparePipelineVersionsResponseBodyData {
	s.Right = v
	return s
}

func (s *ComparePipelineVersionsResponseBodyData) SetScheduleConfigEqual(v bool) *ComparePipelineVersionsResponseBodyData {
	s.ScheduleConfigEqual = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyData) Validate() error {
	if s.Left != nil {
		if err := s.Left.Validate(); err != nil {
			return err
		}
	}
	if s.Right != nil {
		if err := s.Right.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ComparePipelineVersionsResponseBodyDataLeft struct {
	// The normalized JSON object string of the basic information. pipelineName indicates the task name, directory indicates the folder, owner indicates the owner ID, mode indicates the configuration mode, settings indicates the runtime settings object, and enableArrow indicates whether Arrow is enabled. Unset keys may be omitted.
	//
	// example:
	//
	// {"directory":"/orders","enableArrow":false,"mode":"PIPELINE","owner":"12345","pipelineName":"orders_daily","settings":{"speed":{"concurrent":5}}}
	BasicInfo *string `json:"BasicInfo,omitempty" xml:"BasicInfo,omitempty"`
	// The normalized JSON string of the execution configuration or script. steps indicates the execution steps, and order.hops indicates the connections. Steps, connections, and exception handling relationships are sorted, while column mappings retain their original order. You can directly compare the left and right strings. Incremental updates in graph mode require reassembly according to the Steps and Hops of OAPipelineConfig.
	//
	// example:
	//
	// {"steps":[{"name":"read_orders","category":"reader","stepType":"mysql","parameter":{"table":"orders","column":["id"]}},{"name":"write_orders","category":"writer","stepType":"mysql","parameter":{"table":"orders_copy","column":["id"]}}],"order":{"hops":[{"from":"read_orders","to":"write_orders"}]}}
	PipelineConfig *string `json:"PipelineConfig,omitempty" xml:"PipelineConfig,omitempty"`
	// The normalized JSON object string of the scheduling snapshot. Internal keys include scheduleIntervalType (cycle), cronExpression (scheduling time), and owner (owner ID). The value is {} when no scheduling configuration exists. You can directly compare the left and right strings. The snapshot may contain read-only fields. When updating, select only the keys to be modified that are supported by OAScheduleConfig.
	//
	// example:
	//
	// {"cronExpression":"0 0 1 	- 	- ?"}
	ScheduleConfig *string `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty"`
	// The commit version number of this side. The current draft does not have a commit version number.
	//
	// example:
	//
	// 7
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s ComparePipelineVersionsResponseBodyDataLeft) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsResponseBodyDataLeft) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) GetBasicInfo() *string {
	return s.BasicInfo
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) GetPipelineConfig() *string {
	return s.PipelineConfig
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) GetScheduleConfig() *string {
	return s.ScheduleConfig
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) GetVersion() *int32 {
	return s.Version
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) SetBasicInfo(v string) *ComparePipelineVersionsResponseBodyDataLeft {
	s.BasicInfo = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) SetPipelineConfig(v string) *ComparePipelineVersionsResponseBodyDataLeft {
	s.PipelineConfig = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) SetScheduleConfig(v string) *ComparePipelineVersionsResponseBodyDataLeft {
	s.ScheduleConfig = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) SetVersion(v int32) *ComparePipelineVersionsResponseBodyDataLeft {
	s.Version = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataLeft) Validate() error {
	return dara.Validate(s)
}

type ComparePipelineVersionsResponseBodyDataRight struct {
	// The normalized JSON object string of the basic information. pipelineName indicates the task name, directory indicates the folder, owner indicates the owner ID, mode indicates the configuration mode, settings indicates the runtime settings object, and enableArrow indicates whether Arrow is enabled. Unset keys may be omitted.
	//
	// example:
	//
	// {"directory":"/orders","enableArrow":false,"mode":"PIPELINE","owner":"12345","pipelineName":"orders_daily","settings":{"speed":{"concurrent":5}}}
	BasicInfo *string `json:"BasicInfo,omitempty" xml:"BasicInfo,omitempty"`
	// The normalized JSON string of the execution configuration or script. steps indicates the execution steps, and order.hops indicates the connections. Steps, connections, and exception handling relationships are sorted, while column mappings retain their original order. You can directly compare the left and right strings. Incremental updates in graph mode require reassembly according to the Steps and Hops of OAPipelineConfig.
	//
	// example:
	//
	// {"steps":[{"name":"read_orders","category":"reader","stepType":"mysql","parameter":{"table":"orders","column":["id"]}},{"name":"write_orders","category":"writer","stepType":"mysql","parameter":{"table":"orders_copy","column":["id"]}}],"order":{"hops":[{"from":"read_orders","to":"write_orders"}]}}
	PipelineConfig *string `json:"PipelineConfig,omitempty" xml:"PipelineConfig,omitempty"`
	// The normalized JSON object string of the scheduling snapshot. Internal keys include scheduleIntervalType (cycle), cronExpression (scheduling time), and owner (owner ID). The value is {} when no scheduling configuration exists. You can directly compare the left and right strings. The snapshot may contain read-only fields. When updating, select only the keys to be modified that are supported by OAScheduleConfig.
	//
	// example:
	//
	// {"cronExpression":"0 0 4 	- 	- ?"}
	ScheduleConfig *string `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty"`
	// The right commit version number. If RightVersion is not specified, the latest submitted version is used for BASIC projects, and the latest published version is used for dual-environment projects.
	//
	// example:
	//
	// 8
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s ComparePipelineVersionsResponseBodyDataRight) String() string {
	return dara.Prettify(s)
}

func (s ComparePipelineVersionsResponseBodyDataRight) GoString() string {
	return s.String()
}

func (s *ComparePipelineVersionsResponseBodyDataRight) GetBasicInfo() *string {
	return s.BasicInfo
}

func (s *ComparePipelineVersionsResponseBodyDataRight) GetPipelineConfig() *string {
	return s.PipelineConfig
}

func (s *ComparePipelineVersionsResponseBodyDataRight) GetScheduleConfig() *string {
	return s.ScheduleConfig
}

func (s *ComparePipelineVersionsResponseBodyDataRight) GetVersion() *int32 {
	return s.Version
}

func (s *ComparePipelineVersionsResponseBodyDataRight) SetBasicInfo(v string) *ComparePipelineVersionsResponseBodyDataRight {
	s.BasicInfo = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataRight) SetPipelineConfig(v string) *ComparePipelineVersionsResponseBodyDataRight {
	s.PipelineConfig = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataRight) SetScheduleConfig(v string) *ComparePipelineVersionsResponseBodyDataRight {
	s.ScheduleConfig = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataRight) SetVersion(v int32) *ComparePipelineVersionsResponseBodyDataRight {
	s.Version = &v
	return s
}

func (s *ComparePipelineVersionsResponseBodyDataRight) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDisposeAndPlaybookResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *DescribeDisposeAndPlaybookResponseBody
	GetCode() *int32
	SetData(v *DescribeDisposeAndPlaybookResponseBodyData) *DescribeDisposeAndPlaybookResponseBody
	GetData() *DescribeDisposeAndPlaybookResponseBodyData
	SetMessage(v string) *DescribeDisposeAndPlaybookResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeDisposeAndPlaybookResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeDisposeAndPlaybookResponseBody
	GetSuccess() *bool
}

type DescribeDisposeAndPlaybookResponseBody struct {
	// The request status code.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response data.
	//
	// example:
	//
	// {
	//
	//   "PageInfo": {
	//
	//     "CurrentPage": 1,
	//
	//     "PageSize": 10,
	//
	//     "TotalCount": 100
	//
	//   },
	//
	//   "ResponseData": [
	//
	//     {
	//
	//       "EntityId": 0,
	//
	//       "EntityType": "ip",
	//
	//       "OpcodeMap": {
	//
	//         "key": "{\"7\",\"2\"}"
	//
	//       },
	//
	//       "OpcodeSet": [
	//
	//         "7"
	//
	//       ],
	//
	//       "EntityInfo": {
	//
	//         "file_path": "c:/www/leixi.jsp",
	//
	//         "file_hash": "aa0ca926ad948cd820e0a3d9a18c****",
	//
	//         "host_uuid": "efed2cf7-0b77-45d9-a97b-d2cf246b****",
	//
	//         "malware_type": "${aliyun.siem.sas.alert_tag.webshell}",
	//
	//         "host_name": "launch-advisor-2023****"
	//
	//       },
	//
	//       "Dispose": "192.168.*.*",
	//
	//       "Scope": [
	//
	//         "[127608589417****]"
	//
	//       ],
	//
	//       "PlaybookList": [
	//
	//         {
	//
	//           "OpCode": "7",
	//
	//           "OpLevel": "2",
	//
	//           "Description": "WafBlockIP",
	//
	//           "DisplayName": "WafBlockIP",
	//
	//           "TaskConfig": "{\"opCode\":\"3\"}",
	//
	//           "Name": "kill_process_isolate_file",
	//
	//           "Uuid": "kill_process_isolate_file",
	//
	//           "ParamConfig": [
	//
	//             "{\n\t\"ParamConfig\": [\n\t\t{\n\t\t\t\"Field\": \"dispose\",\n\t\t\t\"Necessary\": true,\n\t\t\t\"CheckField\": \"[{&quot;fieldPath&quot;:&quot;$.ip&quot;,&quot;fieldName&quot;:&quot;ip&quot;}]\"\n\t\t},\n\t\t{\n\t\t\t\"Field\": \"alert\",\n\t\t\t\"Necessary\": true,\n\t\t\t\"CheckField\": \"[{&quot;fieldPath&quot;:&quot;$.host_uuid&quot;,&quot;fieldName&quot;:&quot;host_uuid&quot;}]\"\n\t\t},\n\t\t{\n\t\t\t\"Field\": \"scope\",\n\t\t\t\"Necessary\": true,\n\t\t\t\"Value\": \"$.main_user_id\"\n\t\t},\n\t\t{\n\t\t\t\"Field\": \"startTime\",\n\t\t\t\"Necessary\": true\n\t\t},\n\t\t{\n\t\t\t\"Field\": \"endTime\",\n\t\t\t\"Necessary\": true\n\t\t}\n\t]\n}"
	//
	//           ],
	//
	//           "WafPlaybook": false,
	//
	//           "Available": "1",
	//
	//           "UnAvailableCode": "PARAM_INVALID",
	//
	//           "DisposeStatus": "200",
	//
	//           "ErrorMessage": "DisposalEntity failed which description is Aegis Quarantine File , return_info failed which description is Check Aegis Process Result , [ERROR DETAIL] *******.php:file not found"
	//
	//         }
	//
	//       ],
	//
	//       "AlertNum": 1,
	//
	//       "EntityUuid": "85ea4241-798f-4684-a876-65d4f0c3****"
	//
	//     }
	//
	//   ],
	//
	//   "Available": true
	//
	// }
	Data *DescribeDisposeAndPlaybookResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9AAA9ED9-78F4-5021-86DC-D51C7511****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: Successful.
	//
	// - false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeDisposeAndPlaybookResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDisposeAndPlaybookResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDisposeAndPlaybookResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *DescribeDisposeAndPlaybookResponseBody) GetData() *DescribeDisposeAndPlaybookResponseBodyData {
	return s.Data
}

func (s *DescribeDisposeAndPlaybookResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeDisposeAndPlaybookResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDisposeAndPlaybookResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeDisposeAndPlaybookResponseBody) SetCode(v int32) *DescribeDisposeAndPlaybookResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBody) SetData(v *DescribeDisposeAndPlaybookResponseBodyData) *DescribeDisposeAndPlaybookResponseBody {
	s.Data = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBody) SetMessage(v string) *DescribeDisposeAndPlaybookResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBody) SetRequestId(v string) *DescribeDisposeAndPlaybookResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBody) SetSuccess(v bool) *DescribeDisposeAndPlaybookResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDisposeAndPlaybookResponseBodyData struct {
	// Indicates whether an available handling playbook exists.
	Available *bool `json:"Available,omitempty" xml:"Available,omitempty"`
	// The pagination information.
	PageInfo *DescribeDisposeAndPlaybookResponseBodyDataPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The detailed data.
	ResponseData []*DescribeDisposeAndPlaybookResponseBodyDataResponseData `json:"ResponseData,omitempty" xml:"ResponseData,omitempty" type:"Repeated"`
}

func (s DescribeDisposeAndPlaybookResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeDisposeAndPlaybookResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) GetAvailable() *bool {
	return s.Available
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) GetPageInfo() *DescribeDisposeAndPlaybookResponseBodyDataPageInfo {
	return s.PageInfo
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) GetResponseData() []*DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	return s.ResponseData
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) SetAvailable(v bool) *DescribeDisposeAndPlaybookResponseBodyData {
	s.Available = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) SetPageInfo(v *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) *DescribeDisposeAndPlaybookResponseBodyData {
	s.PageInfo = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) SetResponseData(v []*DescribeDisposeAndPlaybookResponseBodyDataResponseData) *DescribeDisposeAndPlaybookResponseBodyData {
	s.ResponseData = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyData) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	if s.ResponseData != nil {
		for _, item := range s.ResponseData {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDisposeAndPlaybookResponseBodyDataPageInfo struct {
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 100
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeDisposeAndPlaybookResponseBodyDataPageInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeDisposeAndPlaybookResponseBodyDataPageInfo) GoString() string {
	return s.String()
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) SetCurrentPage(v int32) *DescribeDisposeAndPlaybookResponseBodyDataPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) SetPageSize(v int32) *DescribeDisposeAndPlaybookResponseBodyDataPageInfo {
	s.PageSize = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) SetTotalCount(v int64) *DescribeDisposeAndPlaybookResponseBodyDataPageInfo {
	s.TotalCount = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataPageInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeDisposeAndPlaybookResponseBodyDataResponseData struct {
	// The number of alerts associated with the entity.
	//
	// example:
	//
	// 1
	AlertNum *int32 `json:"AlertNum,omitempty" xml:"AlertNum,omitempty"`
	// The target object.
	//
	// example:
	//
	// 192.168.*.*
	Dispose *string `json:"Dispose,omitempty" xml:"Dispose,omitempty"`
	// The entity ID.
	//
	// example:
	//
	// 12345****
	EntityId *int64 `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
	// The entity information.
	//
	// example:
	//
	// {"file_path": "c:/www/leixi.jsp","file_hash": "aa0ca926ad948cd820e0a3d9a18c****","host_uuid": "efed2cf7-0b77-45d9-a97b-d2cf246b****","malware_type": "${aliyun.siem.sas.alert_tag.webshell}","host_name": "launch-advisor-2023****"}
	EntityInfo map[string]interface{} `json:"EntityInfo,omitempty" xml:"EntityInfo,omitempty"`
	// The entity type. Valid values:
	//
	// - ip: IP address.
	//
	// - domain: domain name.
	//
	// - url: URL.
	//
	// - process: process.
	//
	// - file: file.
	//
	// - host: host.
	//
	// example:
	//
	// ip
	EntityType *string `json:"EntityType,omitempty" xml:"EntityType,omitempty"`
	// The entity UUID.
	//
	// example:
	//
	// 85ea4241-798f-4684-a876-65d4f0c3****
	EntityUuid *string `json:"EntityUuid,omitempty" xml:"EntityUuid,omitempty"`
	// The key-value pairs of opcode and opLevel.
	//
	// example:
	//
	// {"key":"{\"7\",\"2\"}"}
	OpcodeMap map[string]*string `json:"OpcodeMap,omitempty" xml:"OpcodeMap,omitempty"`
	// The recommended playbook code for entity handling.
	//
	// example:
	//
	// [1,3]
	OpcodeSet []*string `json:"OpcodeSet,omitempty" xml:"OpcodeSet,omitempty" type:"Repeated"`
	// The list of playbooks that can handle the entity.
	//
	// example:
	//
	// [{"name":"Security Center-ECS Security","code":"1"}]
	PlaybookList []*DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList `json:"PlaybookList,omitempty" xml:"PlaybookList,omitempty" type:"Repeated"`
	// The handling scope, which is a list of user IDs available for handling.
	//
	// example:
	//
	// ["[127608589417****]"]
	Scope []interface{} `json:"Scope,omitempty" xml:"Scope,omitempty" type:"Repeated"`
}

func (s DescribeDisposeAndPlaybookResponseBodyDataResponseData) String() string {
	return dara.Prettify(s)
}

func (s DescribeDisposeAndPlaybookResponseBodyDataResponseData) GoString() string {
	return s.String()
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetAlertNum() *int32 {
	return s.AlertNum
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetDispose() *string {
	return s.Dispose
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetEntityId() *int64 {
	return s.EntityId
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetEntityInfo() map[string]interface{} {
	return s.EntityInfo
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetEntityType() *string {
	return s.EntityType
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetEntityUuid() *string {
	return s.EntityUuid
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetOpcodeMap() map[string]*string {
	return s.OpcodeMap
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetOpcodeSet() []*string {
	return s.OpcodeSet
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetPlaybookList() []*DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	return s.PlaybookList
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) GetScope() []interface{} {
	return s.Scope
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetAlertNum(v int32) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.AlertNum = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetDispose(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.Dispose = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetEntityId(v int64) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.EntityId = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetEntityInfo(v map[string]interface{}) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.EntityInfo = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetEntityType(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.EntityType = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetEntityUuid(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.EntityUuid = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetOpcodeMap(v map[string]*string) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.OpcodeMap = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetOpcodeSet(v []*string) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.OpcodeSet = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetPlaybookList(v []*DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.PlaybookList = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) SetScope(v []interface{}) *DescribeDisposeAndPlaybookResponseBodyDataResponseData {
	s.Scope = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseData) Validate() error {
	if s.PlaybookList != nil {
		for _, item := range s.PlaybookList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList struct {
	// Indicates whether the playbook is available. Valid values:
	//
	// - 1: Available.
	//
	// - 0: Unavailable.
	//
	// example:
	//
	// 1
	Available *string `json:"Available,omitempty" xml:"Available,omitempty"`
	// The playbook description.
	//
	// example:
	//
	// WafBlockIP
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The display name of the playbook.
	//
	// example:
	//
	// WafBlockIP
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The handling status.
	//
	// example:
	//
	// 200
	DisposeStatus *string `json:"DisposeStatus,omitempty" xml:"DisposeStatus,omitempty"`
	// The error message for the handling operation.
	//
	// example:
	//
	// DisposalEntity failed which description is Aegis Quarantine File , return_info failed which description is Check Aegis Process Result , [ERROR DETAIL] *******.php:file not found
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The name of the playbook, which is the unique identifier of the playbook.
	//
	// example:
	//
	// kill_process_isolate_file
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The playbook opcode, which corresponds to the recommended playbook opcode for handling the entity.
	//
	// example:
	//
	// 7
	OpCode *string `json:"OpCode,omitempty" xml:"OpCode,omitempty"`
	// Indicates whether one-click event handling is selected by default. Valid values:
	//
	// - 2: Selected.
	//
	// - 1: Displayed only.
	//
	// example:
	//
	// 2
	OpLevel *string `json:"OpLevel,omitempty" xml:"OpLevel,omitempty"`
	// The parameter list of the playbook and the corresponding parameter properties.
	ParamConfig []interface{} `json:"ParamConfig,omitempty" xml:"ParamConfig,omitempty" type:"Repeated"`
	// The opcode configuration.
	//
	// example:
	//
	// {"opCode":"3"}
	TaskConfig *string `json:"TaskConfig,omitempty" xml:"TaskConfig,omitempty"`
	// The code indicating why the playbook is unavailable. Valid values:
	//
	// - PARAM_INVALID: Invalid input parameters.
	//
	// - NO_INGESTION: The corresponding product is not integrated.
	//
	// example:
	//
	// PARAM_INVALID
	UnAvailableCode *string `json:"UnAvailableCode,omitempty" xml:"UnAvailableCode,omitempty"`
	// The UUID of the playbook, which is the unique identifier of the playbook.
	//
	// example:
	//
	// kill_process_isolate_file
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// Indicates whether the playbook is a WAF playbook. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// false
	WafPlaybook *bool `json:"WafPlaybook,omitempty" xml:"WafPlaybook,omitempty"`
}

func (s DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) String() string {
	return dara.Prettify(s)
}

func (s DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GoString() string {
	return s.String()
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetAvailable() *string {
	return s.Available
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetDescription() *string {
	return s.Description
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetDisplayName() *string {
	return s.DisplayName
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetDisposeStatus() *string {
	return s.DisposeStatus
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetName() *string {
	return s.Name
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetOpCode() *string {
	return s.OpCode
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetOpLevel() *string {
	return s.OpLevel
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetParamConfig() []interface{} {
	return s.ParamConfig
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetTaskConfig() *string {
	return s.TaskConfig
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetUnAvailableCode() *string {
	return s.UnAvailableCode
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) GetWafPlaybook() *bool {
	return s.WafPlaybook
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetAvailable(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.Available = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetDescription(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.Description = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetDisplayName(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.DisplayName = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetDisposeStatus(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.DisposeStatus = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetErrorMessage(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetName(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.Name = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetOpCode(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.OpCode = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetOpLevel(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.OpLevel = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetParamConfig(v []interface{}) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.ParamConfig = v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetTaskConfig(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.TaskConfig = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetUnAvailableCode(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.UnAvailableCode = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetUuid(v string) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.Uuid = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) SetWafPlaybook(v bool) *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList {
	s.WafPlaybook = &v
	return s
}

func (s *DescribeDisposeAndPlaybookResponseBodyDataResponseDataPlaybookList) Validate() error {
	return dara.Validate(s)
}

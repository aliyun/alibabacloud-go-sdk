// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListConnector2InstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListConnector2InstanceResponseBody
	GetCode() *string
	SetData(v *ListConnector2InstanceResponseBodyData) *ListConnector2InstanceResponseBody
	GetData() *ListConnector2InstanceResponseBodyData
	SetMessage(v string) *ListConnector2InstanceResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListConnector2InstanceResponseBody
	GetRequestId() *string
	SetStatus(v string) *ListConnector2InstanceResponseBody
	GetStatus() *string
	SetSuccess(v bool) *ListConnector2InstanceResponseBody
	GetSuccess() *bool
}

type ListConnector2InstanceResponseBody struct {
	// The response status code.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// {
	//
	//   "instanceList": [
	//
	//     {
	//
	//       "instanceId": "inst_7127ac2ea3b3xxxxxxxxadfdd9_13673xxx",
	//
	//       "instanceName": "test-instance-1772219375",
	//
	//       "description": "123",
	//
	//       "toolkitName": "yuque",
	//
	//       "toolkitCode": "YUQUE",
	//
	//       "toolkitDescription": "123"
	//
	//     }
	//
	//   ],
	//
	//   "hasNext": true,
	//
	//   "maxResults": 20,
	//
	//   "nextToken": "4a05405025964b51bf6686230332dc30"
	//
	// }
	Data *ListConnector2InstanceResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The message about the request result.
	//
	// example:
	//
	// Requests throttling triggered.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 38F6F720-17DE-58B2-8AA0-B318A3ED8A85
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The status code returned by the API operation.
	//
	// example:
	//
	// 200
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListConnector2InstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListConnector2InstanceResponseBody) GoString() string {
	return s.String()
}

func (s *ListConnector2InstanceResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListConnector2InstanceResponseBody) GetData() *ListConnector2InstanceResponseBodyData {
	return s.Data
}

func (s *ListConnector2InstanceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListConnector2InstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListConnector2InstanceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ListConnector2InstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListConnector2InstanceResponseBody) SetCode(v string) *ListConnector2InstanceResponseBody {
	s.Code = &v
	return s
}

func (s *ListConnector2InstanceResponseBody) SetData(v *ListConnector2InstanceResponseBodyData) *ListConnector2InstanceResponseBody {
	s.Data = v
	return s
}

func (s *ListConnector2InstanceResponseBody) SetMessage(v string) *ListConnector2InstanceResponseBody {
	s.Message = &v
	return s
}

func (s *ListConnector2InstanceResponseBody) SetRequestId(v string) *ListConnector2InstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListConnector2InstanceResponseBody) SetStatus(v string) *ListConnector2InstanceResponseBody {
	s.Status = &v
	return s
}

func (s *ListConnector2InstanceResponseBody) SetSuccess(v bool) *ListConnector2InstanceResponseBody {
	s.Success = &v
	return s
}

func (s *ListConnector2InstanceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListConnector2InstanceResponseBodyData struct {
	// Indicates whether a next page is available.
	//
	// example:
	//
	// True
	HasNext *bool `json:"hasNext,omitempty" xml:"hasNext,omitempty"`
	// The list of instances.
	InstanceList []*ListConnector2InstanceResponseBodyDataInstanceList `json:"instanceList,omitempty" xml:"instanceList,omitempty" type:"Repeated"`
	// The maximum number of entries to return.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token used for token-based pagination. Pass this token in a subsequent request to retrieve the next page.
	//
	// example:
	//
	// 4a05405025964b51bf6686230332dc30
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListConnector2InstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListConnector2InstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListConnector2InstanceResponseBodyData) GetHasNext() *bool {
	return s.HasNext
}

func (s *ListConnector2InstanceResponseBodyData) GetInstanceList() []*ListConnector2InstanceResponseBodyDataInstanceList {
	return s.InstanceList
}

func (s *ListConnector2InstanceResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListConnector2InstanceResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListConnector2InstanceResponseBodyData) SetHasNext(v bool) *ListConnector2InstanceResponseBodyData {
	s.HasNext = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyData) SetInstanceList(v []*ListConnector2InstanceResponseBodyDataInstanceList) *ListConnector2InstanceResponseBodyData {
	s.InstanceList = v
	return s
}

func (s *ListConnector2InstanceResponseBodyData) SetMaxResults(v int32) *ListConnector2InstanceResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyData) SetNextToken(v string) *ListConnector2InstanceResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyData) Validate() error {
	if s.InstanceList != nil {
		for _, item := range s.InstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListConnector2InstanceResponseBodyDataInstanceList struct {
	// The description of the connector connection instance.
	//
	// example:
	//
	// 123
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// inst_7127ac2ea3b3xxxxxxxxadfdd9_13673xxx
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The name of the connection instance.
	//
	// example:
	//
	// test-instance-1772219375
	InstanceName *string `json:"instanceName,omitempty" xml:"instanceName,omitempty"`
	// app code
	//
	// example:
	//
	// YUQUE
	ToolkitCode *string `json:"toolkitCode,omitempty" xml:"toolkitCode,omitempty"`
	// The description of the application.
	//
	// example:
	//
	// 123
	ToolkitDescription *string `json:"toolkitDescription,omitempty" xml:"toolkitDescription,omitempty"`
	// The name of the application.
	//
	// example:
	//
	// yuque
	ToolkitName *string `json:"toolkitName,omitempty" xml:"toolkitName,omitempty"`
}

func (s ListConnector2InstanceResponseBodyDataInstanceList) String() string {
	return dara.Prettify(s)
}

func (s ListConnector2InstanceResponseBodyDataInstanceList) GoString() string {
	return s.String()
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetDescription() *string {
	return s.Description
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetToolkitCode() *string {
	return s.ToolkitCode
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetToolkitDescription() *string {
	return s.ToolkitDescription
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) GetToolkitName() *string {
	return s.ToolkitName
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetDescription(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.Description = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetInstanceId(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.InstanceId = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetInstanceName(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.InstanceName = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetToolkitCode(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.ToolkitCode = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetToolkitDescription(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.ToolkitDescription = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) SetToolkitName(v string) *ListConnector2InstanceResponseBodyDataInstanceList {
	s.ToolkitName = &v
	return s
}

func (s *ListConnector2InstanceResponseBodyDataInstanceList) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudImportPipelineRunItemsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossCloudImportPipelineRunItemsResponseBodyData) *ListCrossCloudImportPipelineRunItemsResponseBody
	GetData() *ListCrossCloudImportPipelineRunItemsResponseBodyData
	SetRequestId(v string) *ListCrossCloudImportPipelineRunItemsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCrossCloudImportPipelineRunItemsResponseBody
	GetSuccess() *bool
}

type ListCrossCloudImportPipelineRunItemsResponseBody struct {
	// The response data.
	Data *ListCrossCloudImportPipelineRunItemsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListCrossCloudImportPipelineRunItemsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudImportPipelineRunItemsResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) GetData() *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	return s.Data
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) SetData(v *ListCrossCloudImportPipelineRunItemsResponseBodyData) *ListCrossCloudImportPipelineRunItemsResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) SetRequestId(v string) *ListCrossCloudImportPipelineRunItemsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) SetSuccess(v bool) *ListCrossCloudImportPipelineRunItemsResponseBody {
	s.Success = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossCloudImportPipelineRunItemsResponseBodyData struct {
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The release items generated at the destination.
	PipelineRunItems []*ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems `json:"PipelineRunItems,omitempty" xml:"PipelineRunItems,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCrossCloudImportPipelineRunItemsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudImportPipelineRunItemsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) GetPipelineRunItems() []*ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	return s.PipelineRunItems
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) SetPageNumber(v int32) *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) SetPageSize(v int32) *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) SetPipelineRunItems(v []*ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	s.PipelineRunItems = v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) SetRequestId(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) SetTotalCount(v int32) *ListCrossCloudImportPipelineRunItemsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyData) Validate() error {
	if s.PipelineRunItems != nil {
		for _, item := range s.PipelineRunItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems struct {
	// The type of the change.
	//
	// example:
	//
	// UPDATE
	ChangeType *string `json:"ChangeType,omitempty" xml:"ChangeType,omitempty"`
	// The error code returned when the operation fails.
	//
	// example:
	//
	// DeploymentFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the operation fails.
	//
	// example:
	//
	// Deployment failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the object in the destination workspace.
	//
	// example:
	//
	// 8600000000000000001
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The name of the object.
	//
	// example:
	//
	// Premium statistics
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The registered name of the node type.
	//
	// example:
	//
	// ODPS_SQL
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// The release status of the object in the destination workspace.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GoString() string {
	return s.String()
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetChangeType() *string {
	return s.ChangeType
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectName() *string {
	return s.ObjectName
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) GetStatus() *string {
	return s.Status
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetChangeType(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ChangeType = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetErrorCode(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ErrorCode = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetErrorMessage(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ErrorMessage = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectId(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectId = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectName(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectName = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectType(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectType = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) SetStatus(v string) *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.Status = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponseBodyDataPipelineRunItems) Validate() error {
	return dara.Validate(s)
}

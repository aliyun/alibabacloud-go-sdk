// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudExportPipelineRunItemsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListCrossCloudExportPipelineRunItemsResponseBodyData) *ListCrossCloudExportPipelineRunItemsResponseBody
	GetData() *ListCrossCloudExportPipelineRunItemsResponseBodyData
	SetRequestId(v string) *ListCrossCloudExportPipelineRunItemsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListCrossCloudExportPipelineRunItemsResponseBody
	GetSuccess() *bool
}

type ListCrossCloudExportPipelineRunItemsResponseBody struct {
	// The response data.
	Data *ListCrossCloudExportPipelineRunItemsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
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

func (s ListCrossCloudExportPipelineRunItemsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudExportPipelineRunItemsResponseBody) GoString() string {
	return s.String()
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) GetData() *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	return s.Data
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) SetData(v *ListCrossCloudExportPipelineRunItemsResponseBodyData) *ListCrossCloudExportPipelineRunItemsResponseBody {
	s.Data = v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) SetRequestId(v string) *ListCrossCloudExportPipelineRunItemsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) SetSuccess(v bool) *ListCrossCloudExportPipelineRunItemsResponseBody {
	s.Success = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListCrossCloudExportPipelineRunItemsResponseBodyData struct {
	// The page number, starting from 1.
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
	// The release items that were packaged at the source.
	PipelineRunItems []*ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems `json:"PipelineRunItems,omitempty" xml:"PipelineRunItems,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// req-cross-cloud
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of matching records.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCrossCloudExportPipelineRunItemsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudExportPipelineRunItemsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) GetPipelineRunItems() []*ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	return s.PipelineRunItems
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) SetPageNumber(v int32) *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) SetPageSize(v int32) *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) SetPipelineRunItems(v []*ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	s.PipelineRunItems = v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) SetRequestId(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	s.RequestId = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) SetTotalCount(v int32) *ListCrossCloudExportPipelineRunItemsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyData) Validate() error {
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

type ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems struct {
	// The type of the change.
	//
	// example:
	//
	// UPDATE
	ChangeType *string `json:"ChangeType,omitempty" xml:"ChangeType,omitempty"`
	// The error code returned when a failure occurs.
	//
	// example:
	//
	// DeploymentFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when a failure occurs.
	//
	// example:
	//
	// Deployment failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the object in the source workspace.
	//
	// example:
	//
	// 8600000000000000001
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The name of the object.
	//
	// example:
	//
	// Premium Statistics
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The registered name of the node type.
	//
	// example:
	//
	// ODPS_SQL
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// The source release version read when the package was created. This field can be empty for offline items.
	//
	// example:
	//
	// 7
	ObjectVersion *string `json:"ObjectVersion,omitempty" xml:"ObjectVersion,omitempty"`
	// The packaging status of the object.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GoString() string {
	return s.String()
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetChangeType() *string {
	return s.ChangeType
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectName() *string {
	return s.ObjectName
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectType() *string {
	return s.ObjectType
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetObjectVersion() *string {
	return s.ObjectVersion
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) GetStatus() *string {
	return s.Status
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetChangeType(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ChangeType = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetErrorCode(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ErrorCode = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetErrorMessage(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ErrorMessage = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectId(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectId = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectName(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectName = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectType(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectType = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetObjectVersion(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.ObjectVersion = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) SetStatus(v string) *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems {
	s.Status = &v
	return s
}

func (s *ListCrossCloudExportPipelineRunItemsResponseBodyDataPipelineRunItems) Validate() error {
	return dara.Validate(s)
}

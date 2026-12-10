// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectDrProgressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListProjectDrProgressResponseBodyData) *ListProjectDrProgressResponseBody
	GetData() *ListProjectDrProgressResponseBodyData
	SetErrorCode(v string) *ListProjectDrProgressResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListProjectDrProgressResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListProjectDrProgressResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListProjectDrProgressResponseBody
	GetRequestId() *string
}

type ListProjectDrProgressResponseBody struct {
	// The paging query results of the zone-disaster recovery transition progress for projects.
	Data *ListProjectDrProgressResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This parameter is empty if the query is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This parameter is empty if the query is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This parameter is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListProjectDrProgressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProjectDrProgressResponseBody) GoString() string {
	return s.String()
}

func (s *ListProjectDrProgressResponseBody) GetData() *ListProjectDrProgressResponseBodyData {
	return s.Data
}

func (s *ListProjectDrProgressResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListProjectDrProgressResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListProjectDrProgressResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListProjectDrProgressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProjectDrProgressResponseBody) SetData(v *ListProjectDrProgressResponseBodyData) *ListProjectDrProgressResponseBody {
	s.Data = v
	return s
}

func (s *ListProjectDrProgressResponseBody) SetErrorCode(v string) *ListProjectDrProgressResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListProjectDrProgressResponseBody) SetErrorMsg(v string) *ListProjectDrProgressResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListProjectDrProgressResponseBody) SetHttpCode(v int32) *ListProjectDrProgressResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListProjectDrProgressResponseBody) SetRequestId(v string) *ListProjectDrProgressResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProjectDrProgressResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListProjectDrProgressResponseBodyData struct {
	// The list of project progress entries on the current page. If an empty list is returned, the pagination fields are omitted in the response.
	DisasterRecoveriesProgress []*ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress `json:"disasterRecoveriesProgress,omitempty" xml:"disasterRecoveriesProgress,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The actual number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of disaster recovery registration records that meet the filter conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListProjectDrProgressResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListProjectDrProgressResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListProjectDrProgressResponseBodyData) GetDisasterRecoveriesProgress() []*ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress {
	return s.DisasterRecoveriesProgress
}

func (s *ListProjectDrProgressResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListProjectDrProgressResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListProjectDrProgressResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListProjectDrProgressResponseBodyData) SetDisasterRecoveriesProgress(v []*ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) *ListProjectDrProgressResponseBodyData {
	s.DisasterRecoveriesProgress = v
	return s
}

func (s *ListProjectDrProgressResponseBodyData) SetPageNumber(v int64) *ListProjectDrProgressResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyData) SetPageSize(v int64) *ListProjectDrProgressResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyData) SetTotalCount(v int64) *ListProjectDrProgressResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyData) Validate() error {
	if s.DisasterRecoveriesProgress != nil {
		for _, item := range s.DisasterRecoveriesProgress {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress struct {
	// The storage disaster recovery status of the project. Valid values:
	//
	// - preparing: enabling
	//
	// - inuse: enabled
	//
	// - shrinking: disabling
	//
	// - normal: restored to normal storage
	//
	// - failed: transition failed
	//
	// If progress data is missing for a project in the list, the system returns preparing for the project and 0.0 for the progress.
	//
	// example:
	//
	// preparing
	DrStatus *string `json:"drStatus,omitempty" xml:"drStatus,omitempty"`
	// The completion ratio of the current enabling or disabling operation. Valid values: 0.0 to 1.0. For example, 0.75 indicates that the current operation is 75% complete. The system returns 1.0 if the transition is successful, and 0.0 if the transition fails. The system also returns 1.0 if no objects are involved in the statistics during the transition. You must check the status together with drStatus.
	//
	// example:
	//
	// 0.75
	Progress *float64 `json:"progress,omitempty" xml:"progress,omitempty"`
	// The name of the project that corresponds to the progress record.
	//
	// example:
	//
	// demo_sales_prod
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
}

func (s ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) String() string {
	return dara.Prettify(s)
}

func (s ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) GoString() string {
	return s.String()
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) GetDrStatus() *string {
	return s.DrStatus
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) GetProgress() *float64 {
	return s.Progress
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) SetDrStatus(v string) *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress {
	s.DrStatus = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) SetProgress(v float64) *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress {
	s.Progress = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) SetProjectName(v string) *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress {
	s.ProjectName = &v
	return s
}

func (s *ListProjectDrProgressResponseBodyDataDisasterRecoveriesProgress) Validate() error {
	return dara.Validate(s)
}

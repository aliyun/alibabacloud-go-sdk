// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTranslationTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListTranslationTasksResponseBody
	GetCode() *string
	SetData(v *ListTranslationTasksResponseBodyData) *ListTranslationTasksResponseBody
	GetData() *ListTranslationTasksResponseBodyData
	SetMessage(v string) *ListTranslationTasksResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListTranslationTasksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListTranslationTasksResponseBody
	GetSuccess() *bool
}

type ListTranslationTasksResponseBody struct {
	// The response code.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The business data.
	Data *ListTranslationTasksResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// 50ABF118-2F9D-51DF-B1FB-1E389817DC47
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListTranslationTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTranslationTasksResponseBody) GoString() string {
	return s.String()
}

func (s *ListTranslationTasksResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListTranslationTasksResponseBody) GetData() *ListTranslationTasksResponseBodyData {
	return s.Data
}

func (s *ListTranslationTasksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListTranslationTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTranslationTasksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListTranslationTasksResponseBody) SetCode(v string) *ListTranslationTasksResponseBody {
	s.Code = &v
	return s
}

func (s *ListTranslationTasksResponseBody) SetData(v *ListTranslationTasksResponseBodyData) *ListTranslationTasksResponseBody {
	s.Data = v
	return s
}

func (s *ListTranslationTasksResponseBody) SetMessage(v string) *ListTranslationTasksResponseBody {
	s.Message = &v
	return s
}

func (s *ListTranslationTasksResponseBody) SetRequestId(v string) *ListTranslationTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTranslationTasksResponseBody) SetSuccess(v bool) *ListTranslationTasksResponseBody {
	s.Success = &v
	return s
}

func (s *ListTranslationTasksResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTranslationTasksResponseBodyData struct {
	// The concurrent usage of the current member. This parameter is returned only when UseNewCommercialFlow is set to true.
	//
	// example:
	//
	// {"SeatTier":"FREE","Categories":[{"Type":"OFFICE","Limit":1,"ProcessingTaskCount":1}]}
	Concurrency *ListTranslationTasksResponseBodyDataConcurrency `json:"Concurrency,omitempty" xml:"Concurrency,omitempty" type:"Struct"`
	// The data list.
	List []*ListTranslationTasksResponseBodyDataList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// The maximum number of results to return per query when you use the NextToken parameter for pagination.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. Valid values:
	//
	// - If **NextToken*	- is empty, no next query is available.
	//
	// - If **NextToken*	- returns a value, the value is the token for the next query.
	//
	// example:
	//
	// AAAAAVpfrV4aVmra0dxbtRB74lmSGzegoejeIqxIET/WdX50
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 5
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListTranslationTasksResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTranslationTasksResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTranslationTasksResponseBodyData) GetConcurrency() *ListTranslationTasksResponseBodyDataConcurrency {
	return s.Concurrency
}

func (s *ListTranslationTasksResponseBodyData) GetList() []*ListTranslationTasksResponseBodyDataList {
	return s.List
}

func (s *ListTranslationTasksResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTranslationTasksResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTranslationTasksResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListTranslationTasksResponseBodyData) SetConcurrency(v *ListTranslationTasksResponseBodyDataConcurrency) *ListTranslationTasksResponseBodyData {
	s.Concurrency = v
	return s
}

func (s *ListTranslationTasksResponseBodyData) SetList(v []*ListTranslationTasksResponseBodyDataList) *ListTranslationTasksResponseBodyData {
	s.List = v
	return s
}

func (s *ListTranslationTasksResponseBodyData) SetMaxResults(v int32) *ListTranslationTasksResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListTranslationTasksResponseBodyData) SetNextToken(v string) *ListTranslationTasksResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListTranslationTasksResponseBodyData) SetTotal(v int64) *ListTranslationTasksResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListTranslationTasksResponseBodyData) Validate() error {
	if s.Concurrency != nil {
		if err := s.Concurrency.Validate(); err != nil {
			return err
		}
	}
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTranslationTasksResponseBodyDataConcurrency struct {
	// The concurrency limit and actual usage of translation tasks in each category for the current member.
	//
	// example:
	//
	// [{"Type":"OFFICE","Limit":1,"ProcessingTaskCount":1},{"Type":"PDF_IMAGE","Limit":1,"ProcessingTaskCount":0},{"Type":"VIDEO","Limit":1,"ProcessingTaskCount":0},{"Type":"REALTIME","Limit":1,"ProcessingTaskCount":0}]
	Categories []*ListTranslationTasksResponseBodyDataConcurrencyCategories `json:"Categories,omitempty" xml:"Categories,omitempty" type:"Repeated"`
	// The seat tier. Valid values: FREE, PRO, and MAX.
	//
	// example:
	//
	// FREE
	SeatTier *string `json:"SeatTier,omitempty" xml:"SeatTier,omitempty"`
}

func (s ListTranslationTasksResponseBodyDataConcurrency) String() string {
	return dara.Prettify(s)
}

func (s ListTranslationTasksResponseBodyDataConcurrency) GoString() string {
	return s.String()
}

func (s *ListTranslationTasksResponseBodyDataConcurrency) GetCategories() []*ListTranslationTasksResponseBodyDataConcurrencyCategories {
	return s.Categories
}

func (s *ListTranslationTasksResponseBodyDataConcurrency) GetSeatTier() *string {
	return s.SeatTier
}

func (s *ListTranslationTasksResponseBodyDataConcurrency) SetCategories(v []*ListTranslationTasksResponseBodyDataConcurrencyCategories) *ListTranslationTasksResponseBodyDataConcurrency {
	s.Categories = v
	return s
}

func (s *ListTranslationTasksResponseBodyDataConcurrency) SetSeatTier(v string) *ListTranslationTasksResponseBodyDataConcurrency {
	s.SeatTier = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataConcurrency) Validate() error {
	if s.Categories != nil {
		for _, item := range s.Categories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTranslationTasksResponseBodyDataConcurrencyCategories struct {
	// The concurrency limit for the current member in this category.
	//
	// example:
	//
	// 1
	Limit *int32 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The number of tasks being processed in this category. Each simultaneous interpretation session is counted as one task.
	//
	// example:
	//
	// 1
	ProcessingTaskCount *int64 `json:"ProcessingTaskCount,omitempty" xml:"ProcessingTaskCount,omitempty"`
	// The task category. Valid values: OFFICE, PDF_IMAGE, VIDEO, and REALTIME.
	//
	// example:
	//
	// OFFICE
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListTranslationTasksResponseBodyDataConcurrencyCategories) String() string {
	return dara.Prettify(s)
}

func (s ListTranslationTasksResponseBodyDataConcurrencyCategories) GoString() string {
	return s.String()
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) GetLimit() *int32 {
	return s.Limit
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) GetProcessingTaskCount() *int64 {
	return s.ProcessingTaskCount
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) GetType() *string {
	return s.Type
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) SetLimit(v int32) *ListTranslationTasksResponseBodyDataConcurrencyCategories {
	s.Limit = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) SetProcessingTaskCount(v int64) *ListTranslationTasksResponseBodyDataConcurrencyCategories {
	s.ProcessingTaskCount = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) SetType(v string) *ListTranslationTasksResponseBodyDataConcurrencyCategories {
	s.Type = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataConcurrencyCategories) Validate() error {
	return dara.Validate(s)
}

type ListTranslationTasksResponseBodyDataList struct {
	// The time when the task was completed. The value is a 13-digit timestamp.
	//
	// example:
	//
	// 1782459562000
	CompleteTime *string `json:"CompleteTime,omitempty" xml:"CompleteTime,omitempty"`
	// The number of credits consumed by the task.
	//
	// example:
	//
	// 81.2992
	CostCredits *float64 `json:"CostCredits,omitempty" xml:"CostCredits,omitempty"`
	// The time consumed by the task, in milliseconds.
	//
	// example:
	//
	// 196
	CostTime *int64 `json:"CostTime,omitempty" xml:"CostTime,omitempty"`
	// The ID of the creator.
	//
	// example:
	//
	// acc_93****c936
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The name of the creator.
	//
	// example:
	//
	// tes_account@test.com
	CreatorName *string `json:"CreatorName,omitempty" xml:"CreatorName,omitempty"`
	// The error message returned when the task fails.
	//
	// example:
	//
	// device offline
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The failure code. This parameter has a value only when the task is blocked because no human voice is detected. Valid value: VIDEO_NO_SPEECH.
	//
	// example:
	//
	// VIDEO_NO_SPEECH
	FailureCode *string `json:"FailureCode,omitempty" xml:"FailureCode,omitempty"`
	// The parsed file format.
	//
	// example:
	//
	// PPTX
	FileFormat *string `json:"FileFormat,omitempty" xml:"FileFormat,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// translated_a_file.pptx
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The time when the task was created. The value is a 13-digit timestamp.
	//
	// example:
	//
	// 1782459562000
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the organization.
	//
	// example:
	//
	// org_c6******cdc2ce7
	OrgId *string `json:"OrgId,omitempty" xml:"OrgId,omitempty"`
	// The address of the source file.
	//
	// example:
	//
	// translated_a_file.pptx
	OriginalFileName *string `json:"OriginalFileName,omitempty" xml:"OriginalFileName,omitempty"`
	// The page count of the uploaded file.
	//
	// example:
	//
	// 21
	PageCount *int64 `json:"PageCount,omitempty" xml:"PageCount,omitempty"`
	// The progress of the task.
	//
	// example:
	//
	// 61
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The language of the source file.
	//
	// example:
	//
	// zh
	SourceLanguage *string `json:"SourceLanguage,omitempty" xml:"SourceLanguage,omitempty"`
	// The start time of the task. The value is a 13-digit timestamp.
	//
	// example:
	//
	// 1782459562000
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The status of the task. Valid values:
	//
	// - CANCELLED: The task is canceled.
	//
	// - COMPLETED: The task is completed.
	//
	// - FAILED: The task failed.
	//
	// - PROCESSING: The task is being processed.
	//
	// - PENDING: The task is pending.
	//
	// - ANALYZED: The task is analyzed.
	//
	// example:
	//
	// CANCELLED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The target language.
	//
	// example:
	//
	// en
	TargetLanguage *string `json:"TargetLanguage,omitempty" xml:"TargetLanguage,omitempty"`
	// The ID of the translation task.
	//
	// example:
	//
	// f9c35b0453b
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The type of the task. Valid values:
	//
	// - DOCUMENT: Document.
	//
	// example:
	//
	// DOCUMENT
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
	// The translation template. Valid values:
	//
	// - common: General.
	//
	// example:
	//
	// common
	Template *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The word count of the uploaded file.
	//
	// example:
	//
	// 1600
	WordCount *int64 `json:"WordCount,omitempty" xml:"WordCount,omitempty"`
	// The ID of the workspace.
	//
	// example:
	//
	// 6458351*****0cc5
	WorkSpaceId *string `json:"WorkSpaceId,omitempty" xml:"WorkSpaceId,omitempty"`
}

func (s ListTranslationTasksResponseBodyDataList) String() string {
	return dara.Prettify(s)
}

func (s ListTranslationTasksResponseBodyDataList) GoString() string {
	return s.String()
}

func (s *ListTranslationTasksResponseBodyDataList) GetCompleteTime() *string {
	return s.CompleteTime
}

func (s *ListTranslationTasksResponseBodyDataList) GetCostCredits() *float64 {
	return s.CostCredits
}

func (s *ListTranslationTasksResponseBodyDataList) GetCostTime() *int64 {
	return s.CostTime
}

func (s *ListTranslationTasksResponseBodyDataList) GetCreator() *string {
	return s.Creator
}

func (s *ListTranslationTasksResponseBodyDataList) GetCreatorName() *string {
	return s.CreatorName
}

func (s *ListTranslationTasksResponseBodyDataList) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListTranslationTasksResponseBodyDataList) GetFailureCode() *string {
	return s.FailureCode
}

func (s *ListTranslationTasksResponseBodyDataList) GetFileFormat() *string {
	return s.FileFormat
}

func (s *ListTranslationTasksResponseBodyDataList) GetFileName() *string {
	return s.FileName
}

func (s *ListTranslationTasksResponseBodyDataList) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListTranslationTasksResponseBodyDataList) GetOrgId() *string {
	return s.OrgId
}

func (s *ListTranslationTasksResponseBodyDataList) GetOriginalFileName() *string {
	return s.OriginalFileName
}

func (s *ListTranslationTasksResponseBodyDataList) GetPageCount() *int64 {
	return s.PageCount
}

func (s *ListTranslationTasksResponseBodyDataList) GetProgress() *int32 {
	return s.Progress
}

func (s *ListTranslationTasksResponseBodyDataList) GetSourceLanguage() *string {
	return s.SourceLanguage
}

func (s *ListTranslationTasksResponseBodyDataList) GetStartTime() *string {
	return s.StartTime
}

func (s *ListTranslationTasksResponseBodyDataList) GetStatus() *string {
	return s.Status
}

func (s *ListTranslationTasksResponseBodyDataList) GetTargetLanguage() *string {
	return s.TargetLanguage
}

func (s *ListTranslationTasksResponseBodyDataList) GetTaskId() *string {
	return s.TaskId
}

func (s *ListTranslationTasksResponseBodyDataList) GetTaskType() *string {
	return s.TaskType
}

func (s *ListTranslationTasksResponseBodyDataList) GetTemplate() *string {
	return s.Template
}

func (s *ListTranslationTasksResponseBodyDataList) GetWordCount() *int64 {
	return s.WordCount
}

func (s *ListTranslationTasksResponseBodyDataList) GetWorkSpaceId() *string {
	return s.WorkSpaceId
}

func (s *ListTranslationTasksResponseBodyDataList) SetCompleteTime(v string) *ListTranslationTasksResponseBodyDataList {
	s.CompleteTime = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetCostCredits(v float64) *ListTranslationTasksResponseBodyDataList {
	s.CostCredits = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetCostTime(v int64) *ListTranslationTasksResponseBodyDataList {
	s.CostTime = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetCreator(v string) *ListTranslationTasksResponseBodyDataList {
	s.Creator = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetCreatorName(v string) *ListTranslationTasksResponseBodyDataList {
	s.CreatorName = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetErrorMessage(v string) *ListTranslationTasksResponseBodyDataList {
	s.ErrorMessage = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetFailureCode(v string) *ListTranslationTasksResponseBodyDataList {
	s.FailureCode = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetFileFormat(v string) *ListTranslationTasksResponseBodyDataList {
	s.FileFormat = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetFileName(v string) *ListTranslationTasksResponseBodyDataList {
	s.FileName = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetGmtCreate(v string) *ListTranslationTasksResponseBodyDataList {
	s.GmtCreate = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetOrgId(v string) *ListTranslationTasksResponseBodyDataList {
	s.OrgId = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetOriginalFileName(v string) *ListTranslationTasksResponseBodyDataList {
	s.OriginalFileName = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetPageCount(v int64) *ListTranslationTasksResponseBodyDataList {
	s.PageCount = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetProgress(v int32) *ListTranslationTasksResponseBodyDataList {
	s.Progress = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetSourceLanguage(v string) *ListTranslationTasksResponseBodyDataList {
	s.SourceLanguage = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetStartTime(v string) *ListTranslationTasksResponseBodyDataList {
	s.StartTime = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetStatus(v string) *ListTranslationTasksResponseBodyDataList {
	s.Status = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetTargetLanguage(v string) *ListTranslationTasksResponseBodyDataList {
	s.TargetLanguage = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetTaskId(v string) *ListTranslationTasksResponseBodyDataList {
	s.TaskId = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetTaskType(v string) *ListTranslationTasksResponseBodyDataList {
	s.TaskType = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetTemplate(v string) *ListTranslationTasksResponseBodyDataList {
	s.Template = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetWordCount(v int64) *ListTranslationTasksResponseBodyDataList {
	s.WordCount = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) SetWorkSpaceId(v string) *ListTranslationTasksResponseBodyDataList {
	s.WorkSpaceId = &v
	return s
}

func (s *ListTranslationTasksResponseBodyDataList) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDetectOssObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorMessage(v string) *SddpDetectOssObjectResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *SddpDetectOssObjectResponseBody
	GetRequestId() *string
	SetResult(v *SddpDetectOssObjectResponseBodyResult) *SddpDetectOssObjectResponseBody
	GetResult() *SddpDetectOssObjectResponseBodyResult
	SetResultId(v string) *SddpDetectOssObjectResponseBody
	GetResultId() *string
	SetState(v string) *SddpDetectOssObjectResponseBody
	GetState() *string
}

type SddpDetectOssObjectResponseBody struct {
	// The cause returned when the identification task fails.
	//
	// example:
	//
	// The file scan timed out. Please submit a new scan.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The unique identifier of the request. You can use the ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The single-file identification results. This parameter is returned only when State is SUCCESS.
	Result *SddpDetectOssObjectResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// The result ID of the identification task. Pass this ID back as the ResultId request parameter when you query the results.
	//
	// example:
	//
	// 6ba7b811-9dad-41d1-80b4-00c04fd430c8
	ResultId *string `json:"ResultId,omitempty" xml:"ResultId,omitempty"`
	// The asynchronous status of the single-file identification task. This status determines whether to continue querying the results. Valid values:
	//
	// - `PROCESSING`: The task is submitted or being processed. Retain the ResultId and continue to query the results by using the same region, bucket, and object name.
	//
	// - `SUCCESS`: The identification task is complete. Read Result to obtain the hit data and risk level.
	//
	// - `FAILED`: The identification task failed. Read ErrorMessage and check object access or file format, or resubmit the task based on the cause.
	//
	// example:
	//
	// PROCESSING
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s SddpDetectOssObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpDetectOssObjectResponseBody) GoString() string {
	return s.String()
}

func (s *SddpDetectOssObjectResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *SddpDetectOssObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpDetectOssObjectResponseBody) GetResult() *SddpDetectOssObjectResponseBodyResult {
	return s.Result
}

func (s *SddpDetectOssObjectResponseBody) GetResultId() *string {
	return s.ResultId
}

func (s *SddpDetectOssObjectResponseBody) GetState() *string {
	return s.State
}

func (s *SddpDetectOssObjectResponseBody) SetErrorMessage(v string) *SddpDetectOssObjectResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *SddpDetectOssObjectResponseBody) SetRequestId(v string) *SddpDetectOssObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpDetectOssObjectResponseBody) SetResult(v *SddpDetectOssObjectResponseBodyResult) *SddpDetectOssObjectResponseBody {
	s.Result = v
	return s
}

func (s *SddpDetectOssObjectResponseBody) SetResultId(v string) *SddpDetectOssObjectResponseBody {
	s.ResultId = &v
	return s
}

func (s *SddpDetectOssObjectResponseBody) SetState(v string) *SddpDetectOssObjectResponseBody {
	s.State = &v
	return s
}

func (s *SddpDetectOssObjectResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SddpDetectOssObjectResponseBodyResult struct {
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The file format ID determined by the identification engine.
	//
	// example:
	//
	// 1
	Category *int64 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The file category code. You can call SddpListFileCategories to obtain this code.
	//
	// example:
	//
	// 3
	FileCategoryCode *int64 `json:"FileCategoryCode,omitempty" xml:"FileCategoryCode,omitempty"`
	// The MD5 digest of the object content.
	//
	// example:
	//
	// 57a449cbbe0cdd5ce7ef446aa96fbda1
	FileMd5 *string `json:"FileMd5,omitempty" xml:"FileMd5,omitempty"`
	// Specifies whether sensitive data is identified. A value of true indicates that sensitive data is identified.
	IsSensitive *bool `json:"IsSensitive,omitempty" xml:"IsSensitive,omitempty"`
	// The MIME type of the object.
	//
	// example:
	//
	// application/pdf
	MimeType *string `json:"MimeType,omitempty" xml:"MimeType,omitempty"`
	// The full name of the object, including the directory prefix. The object key is case-sensitive.
	//
	// example:
	//
	// reports/2026/summary.pdf
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The risk level ID. ID `1` corresponds to `S0`, and IDs `2` to `11` correspond to `S1` to `S10` in sequence. A larger number indicates a higher risk level.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The number of identification rules hit by the object.
	//
	// example:
	//
	// 3
	RuleCount *int32 `json:"RuleCount,omitempty" xml:"RuleCount,omitempty"`
	// The number of sensitive data entries hit in the object.
	//
	// example:
	//
	// 12
	SensitiveCount *int32 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// The hit sensitive data entries, including the identification rules and hit information.
	SensitiveData []*SddpDetectOssObjectResponseBodyResultSensitiveData `json:"SensitiveData,omitempty" xml:"SensitiveData,omitempty" type:"Repeated"`
	// The size of the object. Unit: bytes.
	//
	// example:
	//
	// 1048576
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The ID of the identification template used for OSS.
	//
	// example:
	//
	// 99
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s SddpDetectOssObjectResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s SddpDetectOssObjectResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SddpDetectOssObjectResponseBodyResult) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpDetectOssObjectResponseBodyResult) GetCategory() *int64 {
	return s.Category
}

func (s *SddpDetectOssObjectResponseBodyResult) GetFileCategoryCode() *int64 {
	return s.FileCategoryCode
}

func (s *SddpDetectOssObjectResponseBodyResult) GetFileMd5() *string {
	return s.FileMd5
}

func (s *SddpDetectOssObjectResponseBodyResult) GetIsSensitive() *bool {
	return s.IsSensitive
}

func (s *SddpDetectOssObjectResponseBodyResult) GetMimeType() *string {
	return s.MimeType
}

func (s *SddpDetectOssObjectResponseBodyResult) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *SddpDetectOssObjectResponseBodyResult) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *SddpDetectOssObjectResponseBodyResult) GetRuleCount() *int32 {
	return s.RuleCount
}

func (s *SddpDetectOssObjectResponseBodyResult) GetSensitiveCount() *int32 {
	return s.SensitiveCount
}

func (s *SddpDetectOssObjectResponseBodyResult) GetSensitiveData() []*SddpDetectOssObjectResponseBodyResultSensitiveData {
	return s.SensitiveData
}

func (s *SddpDetectOssObjectResponseBodyResult) GetSize() *int64 {
	return s.Size
}

func (s *SddpDetectOssObjectResponseBodyResult) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *SddpDetectOssObjectResponseBodyResult) SetBucketName(v string) *SddpDetectOssObjectResponseBodyResult {
	s.BucketName = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetCategory(v int64) *SddpDetectOssObjectResponseBodyResult {
	s.Category = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetFileCategoryCode(v int64) *SddpDetectOssObjectResponseBodyResult {
	s.FileCategoryCode = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetFileMd5(v string) *SddpDetectOssObjectResponseBodyResult {
	s.FileMd5 = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetIsSensitive(v bool) *SddpDetectOssObjectResponseBodyResult {
	s.IsSensitive = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetMimeType(v string) *SddpDetectOssObjectResponseBodyResult {
	s.MimeType = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetObjectKey(v string) *SddpDetectOssObjectResponseBodyResult {
	s.ObjectKey = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetRiskLevelId(v int64) *SddpDetectOssObjectResponseBodyResult {
	s.RiskLevelId = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetRuleCount(v int32) *SddpDetectOssObjectResponseBodyResult {
	s.RuleCount = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetSensitiveCount(v int32) *SddpDetectOssObjectResponseBodyResult {
	s.SensitiveCount = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetSensitiveData(v []*SddpDetectOssObjectResponseBodyResultSensitiveData) *SddpDetectOssObjectResponseBodyResult {
	s.SensitiveData = v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetSize(v int64) *SddpDetectOssObjectResponseBodyResult {
	s.Size = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) SetTemplateId(v int64) *SddpDetectOssObjectResponseBodyResult {
	s.TemplateId = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResult) Validate() error {
	if s.SensitiveData != nil {
		for _, item := range s.SensitiveData {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpDetectOssObjectResponseBodyResultSensitiveData struct {
	// The data category of the hit entry.
	//
	// example:
	//
	// Email
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The number of times the rule is hit.
	//
	// example:
	//
	// 12
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The hit samples returned for the entry.
	Data []*string `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The description of the hit data category or rule.
	//
	// example:
	//
	// Email address
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the identification rule associated with the hit entry.
	//
	// example:
	//
	// 2601
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The sensitivity level of the hit entry.
	//
	// example:
	//
	// 2
	SensitiveLevel *int64 `json:"SensitiveLevel,omitempty" xml:"SensitiveLevel,omitempty"`
}

func (s SddpDetectOssObjectResponseBodyResultSensitiveData) String() string {
	return dara.Prettify(s)
}

func (s SddpDetectOssObjectResponseBodyResultSensitiveData) GoString() string {
	return s.String()
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetCategory() *string {
	return s.Category
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetCount() *int64 {
	return s.Count
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetData() []*string {
	return s.Data
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetDescription() *string {
	return s.Description
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetId() *int64 {
	return s.Id
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) GetSensitiveLevel() *int64 {
	return s.SensitiveLevel
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetCategory(v string) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.Category = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetCount(v int64) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.Count = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetData(v []*string) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.Data = v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetDescription(v string) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.Description = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetId(v int64) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.Id = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) SetSensitiveLevel(v int64) *SddpDetectOssObjectResponseBodyResultSensitiveData {
	s.SensitiveLevel = &v
	return s
}

func (s *SddpDetectOssObjectResponseBodyResultSensitiveData) Validate() error {
	return dara.Validate(s)
}

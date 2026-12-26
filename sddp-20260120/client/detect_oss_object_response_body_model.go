// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectOssObjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorMessage(v string) *DetectOssObjectResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *DetectOssObjectResponseBody
	GetRequestId() *string
	SetResult(v *DetectOssObjectResponseBodyResult) *DetectOssObjectResponseBody
	GetResult() *DetectOssObjectResponseBodyResult
	SetResultId(v string) *DetectOssObjectResponseBody
	GetResultId() *string
	SetState(v string) *DetectOssObjectResponseBody
	GetState() *string
}

type DetectOssObjectResponseBody struct {
	// The reason for the detection failure. This parameter is returned when State is FAILED.
	//
	// example:
	//
	// The file scan timed out. Please submit a new scan.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The unique identifier of the API request, which is used to troubleshoot request issues. A new request ID is generated for each call.
	//
	// example:
	//
	// 8D293EB5-36A9-4C53-A71F-CC78D749E3AD
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The detection result of a single OSS object. This parameter is returned only when State is SUCCESS.
	Result *DetectOssObjectResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// The ID of the detection result. Multiple queries for the same task share this ID. Pass it as ResultId in the next call.
	//
	// example:
	//
	// 832bce4f-2bb5-40cb-9777-b4502ac955af
	ResultId *string `json:"ResultId,omitempty" xml:"ResultId,omitempty"`
	// The status of the task. PROCESSING indicates that the task is being processed and you can continue to query. SUCCESS indicates that the detection is successful and you can read Result. FAILED indicates that the detection failed and you can view ErrorMessage.
	//
	// example:
	//
	// SUCCESS
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s DetectOssObjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DetectOssObjectResponseBody) GoString() string {
	return s.String()
}

func (s *DetectOssObjectResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DetectOssObjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DetectOssObjectResponseBody) GetResult() *DetectOssObjectResponseBodyResult {
	return s.Result
}

func (s *DetectOssObjectResponseBody) GetResultId() *string {
	return s.ResultId
}

func (s *DetectOssObjectResponseBody) GetState() *string {
	return s.State
}

func (s *DetectOssObjectResponseBody) SetErrorMessage(v string) *DetectOssObjectResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DetectOssObjectResponseBody) SetRequestId(v string) *DetectOssObjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *DetectOssObjectResponseBody) SetResult(v *DetectOssObjectResponseBodyResult) *DetectOssObjectResponseBody {
	s.Result = v
	return s
}

func (s *DetectOssObjectResponseBody) SetResultId(v string) *DetectOssObjectResponseBody {
	s.ResultId = &v
	return s
}

func (s *DetectOssObjectResponseBody) SetState(v string) *DetectOssObjectResponseBody {
	s.State = &v
	return s
}

func (s *DetectOssObjectResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DetectOssObjectResponseBodyResult struct {
	// The name of the bucket where the detected object is located.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the file format determined by the detection engine.
	//
	// example:
	//
	// 800021
	Category *int64 `json:"Category,omitempty" xml:"Category,omitempty"`
	// The code of the category to which the file belongs.
	//
	// example:
	//
	// 2
	FileCategoryCode *int64 `json:"FileCategoryCode,omitempty" xml:"FileCategoryCode,omitempty"`
	// The MD5 digest of the file content.
	//
	// example:
	//
	// b8910f32add4d36365979687032deaf2
	FileMd5 *string `json:"FileMd5,omitempty" xml:"FileMd5,omitempty"`
	// Indicates whether the object contains sensitive data. A value of true indicates that sensitive data is detected. A value of false indicates that no sensitive data is detected.
	IsSensitive *bool `json:"IsSensitive,omitempty" xml:"IsSensitive,omitempty"`
	// The MIME type of the file.
	//
	// example:
	//
	// text/csv
	MimeType *string `json:"MimeType,omitempty" xml:"MimeType,omitempty"`
	// The full name of the detected object, including the directory prefix.
	//
	// example:
	//
	// examples/devices.csv
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The ID of the object risk level evaluated by the detection template.
	//
	// example:
	//
	// 3
	RiskLevelId *int64 `json:"RiskLevelId,omitempty" xml:"RiskLevelId,omitempty"`
	// The number of different detection rules matched by the object.
	//
	// example:
	//
	// 1
	RuleCount *int32 `json:"RuleCount,omitempty" xml:"RuleCount,omitempty"`
	// The total number of sensitive data samples returned by all rule hits. For the actual number of hits for each rule, see the corresponding Count.
	//
	// example:
	//
	// 10
	SensitiveCount *int32 `json:"SensitiveCount,omitempty" xml:"SensitiveCount,omitempty"`
	// The detection details of the rule hits, including the number of hits and samples.
	SensitiveData []*DetectOssObjectResponseBodyResultSensitiveData `json:"SensitiveData,omitempty" xml:"SensitiveData,omitempty" type:"Repeated"`
	// The size of the object, in bytes.
	//
	// example:
	//
	// 5321
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The ID of the template actually used for this detection.
	//
	// example:
	//
	// 10
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s DetectOssObjectResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s DetectOssObjectResponseBodyResult) GoString() string {
	return s.String()
}

func (s *DetectOssObjectResponseBodyResult) GetBucketName() *string {
	return s.BucketName
}

func (s *DetectOssObjectResponseBodyResult) GetCategory() *int64 {
	return s.Category
}

func (s *DetectOssObjectResponseBodyResult) GetFileCategoryCode() *int64 {
	return s.FileCategoryCode
}

func (s *DetectOssObjectResponseBodyResult) GetFileMd5() *string {
	return s.FileMd5
}

func (s *DetectOssObjectResponseBodyResult) GetIsSensitive() *bool {
	return s.IsSensitive
}

func (s *DetectOssObjectResponseBodyResult) GetMimeType() *string {
	return s.MimeType
}

func (s *DetectOssObjectResponseBodyResult) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *DetectOssObjectResponseBodyResult) GetRiskLevelId() *int64 {
	return s.RiskLevelId
}

func (s *DetectOssObjectResponseBodyResult) GetRuleCount() *int32 {
	return s.RuleCount
}

func (s *DetectOssObjectResponseBodyResult) GetSensitiveCount() *int32 {
	return s.SensitiveCount
}

func (s *DetectOssObjectResponseBodyResult) GetSensitiveData() []*DetectOssObjectResponseBodyResultSensitiveData {
	return s.SensitiveData
}

func (s *DetectOssObjectResponseBodyResult) GetSize() *int64 {
	return s.Size
}

func (s *DetectOssObjectResponseBodyResult) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *DetectOssObjectResponseBodyResult) SetBucketName(v string) *DetectOssObjectResponseBodyResult {
	s.BucketName = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetCategory(v int64) *DetectOssObjectResponseBodyResult {
	s.Category = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetFileCategoryCode(v int64) *DetectOssObjectResponseBodyResult {
	s.FileCategoryCode = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetFileMd5(v string) *DetectOssObjectResponseBodyResult {
	s.FileMd5 = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetIsSensitive(v bool) *DetectOssObjectResponseBodyResult {
	s.IsSensitive = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetMimeType(v string) *DetectOssObjectResponseBodyResult {
	s.MimeType = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetObjectKey(v string) *DetectOssObjectResponseBodyResult {
	s.ObjectKey = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetRiskLevelId(v int64) *DetectOssObjectResponseBodyResult {
	s.RiskLevelId = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetRuleCount(v int32) *DetectOssObjectResponseBodyResult {
	s.RuleCount = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetSensitiveCount(v int32) *DetectOssObjectResponseBodyResult {
	s.SensitiveCount = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetSensitiveData(v []*DetectOssObjectResponseBodyResultSensitiveData) *DetectOssObjectResponseBodyResult {
	s.SensitiveData = v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetSize(v int64) *DetectOssObjectResponseBodyResult {
	s.Size = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) SetTemplateId(v int64) *DetectOssObjectResponseBodyResult {
	s.TemplateId = &v
	return s
}

func (s *DetectOssObjectResponseBodyResult) Validate() error {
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

type DetectOssObjectResponseBodyResultSensitiveData struct {
	// The category of the data matched by the rule. If no category name is returned, this field is an empty string.
	//
	// example:
	//
	// Device identifier
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The number of times the rule is matched in the object, which may be greater than the number of samples in the Data array.
	//
	// example:
	//
	// 100
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The list of samples matched by the rule, which may contain the original sensitive text. Avoid recording samples directly in logs.
	Data []*string `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The name of the matched detection rule.
	//
	// example:
	//
	// MAC address
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the matched detection rule.
	//
	// example:
	//
	// 2675
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The sensitivity level of the data matched by the rule. For the overall risk level of the object, see RiskLevelId.
	//
	// example:
	//
	// 0
	SensitiveLevel *int64 `json:"SensitiveLevel,omitempty" xml:"SensitiveLevel,omitempty"`
}

func (s DetectOssObjectResponseBodyResultSensitiveData) String() string {
	return dara.Prettify(s)
}

func (s DetectOssObjectResponseBodyResultSensitiveData) GoString() string {
	return s.String()
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetCategory() *string {
	return s.Category
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetCount() *int64 {
	return s.Count
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetData() []*string {
	return s.Data
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetDescription() *string {
	return s.Description
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetId() *int64 {
	return s.Id
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) GetSensitiveLevel() *int64 {
	return s.SensitiveLevel
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetCategory(v string) *DetectOssObjectResponseBodyResultSensitiveData {
	s.Category = &v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetCount(v int64) *DetectOssObjectResponseBodyResultSensitiveData {
	s.Count = &v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetData(v []*string) *DetectOssObjectResponseBodyResultSensitiveData {
	s.Data = v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetDescription(v string) *DetectOssObjectResponseBodyResultSensitiveData {
	s.Description = &v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetId(v int64) *DetectOssObjectResponseBodyResultSensitiveData {
	s.Id = &v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) SetSensitiveLevel(v int64) *DetectOssObjectResponseBodyResultSensitiveData {
	s.SensitiveLevel = &v
	return s
}

func (s *DetectOssObjectResponseBodyResultSensitiveData) Validate() error {
	return dara.Validate(s)
}

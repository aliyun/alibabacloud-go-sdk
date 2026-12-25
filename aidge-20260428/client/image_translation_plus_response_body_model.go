// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationPlusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ImageTranslationPlusResponseBody
	GetCode() *string
	SetData(v *ImageTranslationPlusResponseBodyData) *ImageTranslationPlusResponseBody
	GetData() *ImageTranslationPlusResponseBodyData
	SetMessage(v string) *ImageTranslationPlusResponseBody
	GetMessage() *string
	SetRequestId(v string) *ImageTranslationPlusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ImageTranslationPlusResponseBody
	GetSuccess() *bool
}

type ImageTranslationPlusResponseBody struct {
	// The error code. This parameter is not returned for successful calls.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The submission result of the asynchronous task.
	Data *ImageTranslationPlusResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message. This parameter is not returned for successful calls.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// E1AD60F1-BAC7-546B-9533-E7AD02B16E3F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - true: The call is successful.
	//
	// - false: The call fails.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ImageTranslationPlusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBody) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBody) GetCode() *string {
	return s.Code
}

func (s *ImageTranslationPlusResponseBody) GetData() *ImageTranslationPlusResponseBodyData {
	return s.Data
}

func (s *ImageTranslationPlusResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ImageTranslationPlusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ImageTranslationPlusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ImageTranslationPlusResponseBody) SetCode(v string) *ImageTranslationPlusResponseBody {
	s.Code = &v
	return s
}

func (s *ImageTranslationPlusResponseBody) SetData(v *ImageTranslationPlusResponseBodyData) *ImageTranslationPlusResponseBody {
	s.Data = v
	return s
}

func (s *ImageTranslationPlusResponseBody) SetMessage(v string) *ImageTranslationPlusResponseBody {
	s.Message = &v
	return s
}

func (s *ImageTranslationPlusResponseBody) SetRequestId(v string) *ImageTranslationPlusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ImageTranslationPlusResponseBody) SetSuccess(v bool) *ImageTranslationPlusResponseBody {
	s.Success = &v
	return s
}

func (s *ImageTranslationPlusResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ImageTranslationPlusResponseBodyData struct {
	// The editor protocol information. This parameter is returned only when UseImageEditor is set to true.
	GenFiles []*ImageTranslationPlusResponseBodyDataGenFiles `json:"GenFiles,omitempty" xml:"GenFiles,omitempty" type:"Repeated"`
	// The translated image result.
	ResultList []*ImageTranslationPlusResponseBodyDataResultList `json:"ResultList,omitempty" xml:"ResultList,omitempty" type:"Repeated"`
	// The ID of the asynchronous task. You can use this ID to poll the result by calling the queryTaskResult operation.
	//
	// example:
	//
	// task-abc123
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The usage information, which includes the number of processed images.
	//
	// example:
	//
	// {"ProcessedImageCount":1}
	UsageMap *ImageTranslationPlusResponseBodyDataUsageMap `json:"UsageMap,omitempty" xml:"UsageMap,omitempty" type:"Struct"`
}

func (s ImageTranslationPlusResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBodyData) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBodyData) GetGenFiles() []*ImageTranslationPlusResponseBodyDataGenFiles {
	return s.GenFiles
}

func (s *ImageTranslationPlusResponseBodyData) GetResultList() []*ImageTranslationPlusResponseBodyDataResultList {
	return s.ResultList
}

func (s *ImageTranslationPlusResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *ImageTranslationPlusResponseBodyData) GetUsageMap() *ImageTranslationPlusResponseBodyDataUsageMap {
	return s.UsageMap
}

func (s *ImageTranslationPlusResponseBodyData) SetGenFiles(v []*ImageTranslationPlusResponseBodyDataGenFiles) *ImageTranslationPlusResponseBodyData {
	s.GenFiles = v
	return s
}

func (s *ImageTranslationPlusResponseBodyData) SetResultList(v []*ImageTranslationPlusResponseBodyDataResultList) *ImageTranslationPlusResponseBodyData {
	s.ResultList = v
	return s
}

func (s *ImageTranslationPlusResponseBodyData) SetTaskId(v string) *ImageTranslationPlusResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyData) SetUsageMap(v *ImageTranslationPlusResponseBodyDataUsageMap) *ImageTranslationPlusResponseBodyData {
	s.UsageMap = v
	return s
}

func (s *ImageTranslationPlusResponseBodyData) Validate() error {
	if s.GenFiles != nil {
		for _, item := range s.GenFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ResultList != nil {
		for _, item := range s.ResultList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UsageMap != nil {
		if err := s.UsageMap.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ImageTranslationPlusResponseBodyDataGenFiles struct {
	// The editor details.
	//
	// example:
	//
	// Layer information
	EditInfo *string `json:"EditInfo,omitempty" xml:"EditInfo,omitempty"`
	// The layer information result.
	ResultList []*ImageTranslationPlusResponseBodyDataGenFilesResultList `json:"ResultList,omitempty" xml:"ResultList,omitempty" type:"Repeated"`
	// The URL of the image.
	//
	// example:
	//
	// image
	SrcImage *string `json:"SrcImage,omitempty" xml:"SrcImage,omitempty"`
}

func (s ImageTranslationPlusResponseBodyDataGenFiles) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBodyDataGenFiles) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) GetEditInfo() *string {
	return s.EditInfo
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) GetResultList() []*ImageTranslationPlusResponseBodyDataGenFilesResultList {
	return s.ResultList
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) GetSrcImage() *string {
	return s.SrcImage
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) SetEditInfo(v string) *ImageTranslationPlusResponseBodyDataGenFiles {
	s.EditInfo = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) SetResultList(v []*ImageTranslationPlusResponseBodyDataGenFilesResultList) *ImageTranslationPlusResponseBodyDataGenFiles {
	s.ResultList = v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) SetSrcImage(v string) *ImageTranslationPlusResponseBodyDataGenFiles {
	s.SrcImage = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataGenFiles) Validate() error {
	if s.ResultList != nil {
		for _, item := range s.ResultList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ImageTranslationPlusResponseBodyDataGenFilesResultList struct {
	// The URL of the translated image.
	//
	// example:
	//
	// Image information
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The translation language.
	//
	// example:
	//
	// en
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
}

func (s ImageTranslationPlusResponseBodyDataGenFilesResultList) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBodyDataGenFilesResultList) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBodyDataGenFilesResultList) GetFileUrl() *string {
	return s.FileUrl
}

func (s *ImageTranslationPlusResponseBodyDataGenFilesResultList) GetLanguage() *string {
	return s.Language
}

func (s *ImageTranslationPlusResponseBodyDataGenFilesResultList) SetFileUrl(v string) *ImageTranslationPlusResponseBodyDataGenFilesResultList {
	s.FileUrl = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataGenFilesResultList) SetLanguage(v string) *ImageTranslationPlusResponseBodyDataGenFilesResultList {
	s.Language = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataGenFilesResultList) Validate() error {
	return dara.Validate(s)
}

type ImageTranslationPlusResponseBodyDataResultList struct {
	// The file path.
	//
	// example:
	//
	// https://img.alicdn.com/example.png
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
}

func (s ImageTranslationPlusResponseBodyDataResultList) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBodyDataResultList) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBodyDataResultList) GetFileUrl() *string {
	return s.FileUrl
}

func (s *ImageTranslationPlusResponseBodyDataResultList) SetFileUrl(v string) *ImageTranslationPlusResponseBodyDataResultList {
	s.FileUrl = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataResultList) Validate() error {
	return dara.Validate(s)
}

type ImageTranslationPlusResponseBodyDataUsageMap struct {
	// The number of processed images.
	//
	// example:
	//
	// 1
	ProcessedImageCount *int64 `json:"ProcessedImageCount,omitempty" xml:"ProcessedImageCount,omitempty"`
}

func (s ImageTranslationPlusResponseBodyDataUsageMap) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationPlusResponseBodyDataUsageMap) GoString() string {
	return s.String()
}

func (s *ImageTranslationPlusResponseBodyDataUsageMap) GetProcessedImageCount() *int64 {
	return s.ProcessedImageCount
}

func (s *ImageTranslationPlusResponseBodyDataUsageMap) SetProcessedImageCount(v int64) *ImageTranslationPlusResponseBodyDataUsageMap {
	s.ProcessedImageCount = &v
	return s
}

func (s *ImageTranslationPlusResponseBodyDataUsageMap) Validate() error {
	return dara.Validate(s)
}

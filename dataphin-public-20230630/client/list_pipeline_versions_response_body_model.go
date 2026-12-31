// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineVersionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListPipelineVersionsResponseBody
	GetCode() *string
	SetData(v *ListPipelineVersionsResponseBodyData) *ListPipelineVersionsResponseBody
	GetData() *ListPipelineVersionsResponseBodyData
	SetHttpStatusCode(v int32) *ListPipelineVersionsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListPipelineVersionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListPipelineVersionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListPipelineVersionsResponseBody
	GetSuccess() *bool
}

type ListPipelineVersionsResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The list of submitted versions.
	Data *ListPipelineVersionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP response code.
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

func (s ListPipelineVersionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListPipelineVersionsResponseBody) GetData() *ListPipelineVersionsResponseBodyData {
	return s.Data
}

func (s *ListPipelineVersionsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListPipelineVersionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListPipelineVersionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPipelineVersionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListPipelineVersionsResponseBody) SetCode(v string) *ListPipelineVersionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListPipelineVersionsResponseBody) SetData(v *ListPipelineVersionsResponseBodyData) *ListPipelineVersionsResponseBody {
	s.Data = v
	return s
}

func (s *ListPipelineVersionsResponseBody) SetHttpStatusCode(v int32) *ListPipelineVersionsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListPipelineVersionsResponseBody) SetMessage(v string) *ListPipelineVersionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListPipelineVersionsResponseBody) SetRequestId(v string) *ListPipelineVersionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPipelineVersionsResponseBody) SetSuccess(v bool) *ListPipelineVersionsResponseBody {
	s.Success = &v
	return s
}

func (s *ListPipelineVersionsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelineVersionsResponseBodyData struct {
	// Returns up to 100 recent submit records in descending order of Version, excluding unsubmitted drafts. The first record is the latest submission, which may not be published in dual-environment projects.
	Versions []*ListPipelineVersionsResponseBodyDataVersions `json:"Versions,omitempty" xml:"Versions,omitempty" type:"Repeated"`
}

func (s ListPipelineVersionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsResponseBodyData) GetVersions() []*ListPipelineVersionsResponseBodyDataVersions {
	return s.Versions
}

func (s *ListPipelineVersionsResponseBodyData) SetVersions(v []*ListPipelineVersionsResponseBodyDataVersions) *ListPipelineVersionsResponseBodyData {
	s.Versions = v
	return s
}

func (s *ListPipelineVersionsResponseBodyData) Validate() error {
	if s.Versions != nil {
		for _, item := range s.Versions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelineVersionsResponseBodyDataVersions struct {
	// The submission comment.
	//
	// example:
	//
	// Adjust the daily scheduling time to 04:00
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Specifies whether the version is published. Valid values: true: Published. false: Not published.
	//
	// example:
	//
	// true
	Published *bool `json:"Published,omitempty" xml:"Published,omitempty"`
	// The submission time. It is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1767225600000
	SubmitTime *int64 `json:"SubmitTime,omitempty" xml:"SubmitTime,omitempty"`
	// The display name of the submitter. Do not use this field if the user ID is required.
	//
	// example:
	//
	// Zhang San
	Submitter *string `json:"Submitter,omitempty" xml:"Submitter,omitempty"`
	// The submitted version.
	//
	// example:
	//
	// 8
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s ListPipelineVersionsResponseBodyDataVersions) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineVersionsResponseBodyDataVersions) GoString() string {
	return s.String()
}

func (s *ListPipelineVersionsResponseBodyDataVersions) GetComment() *string {
	return s.Comment
}

func (s *ListPipelineVersionsResponseBodyDataVersions) GetPublished() *bool {
	return s.Published
}

func (s *ListPipelineVersionsResponseBodyDataVersions) GetSubmitTime() *int64 {
	return s.SubmitTime
}

func (s *ListPipelineVersionsResponseBodyDataVersions) GetSubmitter() *string {
	return s.Submitter
}

func (s *ListPipelineVersionsResponseBodyDataVersions) GetVersion() *int32 {
	return s.Version
}

func (s *ListPipelineVersionsResponseBodyDataVersions) SetComment(v string) *ListPipelineVersionsResponseBodyDataVersions {
	s.Comment = &v
	return s
}

func (s *ListPipelineVersionsResponseBodyDataVersions) SetPublished(v bool) *ListPipelineVersionsResponseBodyDataVersions {
	s.Published = &v
	return s
}

func (s *ListPipelineVersionsResponseBodyDataVersions) SetSubmitTime(v int64) *ListPipelineVersionsResponseBodyDataVersions {
	s.SubmitTime = &v
	return s
}

func (s *ListPipelineVersionsResponseBodyDataVersions) SetSubmitter(v string) *ListPipelineVersionsResponseBodyDataVersions {
	s.Submitter = &v
	return s
}

func (s *ListPipelineVersionsResponseBodyDataVersions) SetVersion(v int32) *ListPipelineVersionsResponseBodyDataVersions {
	s.Version = &v
	return s
}

func (s *ListPipelineVersionsResponseBodyDataVersions) Validate() error {
	return dara.Validate(s)
}

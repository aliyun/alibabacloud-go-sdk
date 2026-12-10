// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFilePreviewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAgentFilePreviewResponseBody
	GetCode() *string
	SetData(v *GetAgentFilePreviewResponseBodyData) *GetAgentFilePreviewResponseBody
	GetData() *GetAgentFilePreviewResponseBodyData
	SetHttpStatusCode(v int32) *GetAgentFilePreviewResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetAgentFilePreviewResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAgentFilePreviewResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAgentFilePreviewResponseBody
	GetSuccess() *bool
}

type GetAgentFilePreviewResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business result of previewing the text file of the agent.
	Data *GetAgentFilePreviewResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the call result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetAgentFilePreviewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFilePreviewResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentFilePreviewResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAgentFilePreviewResponseBody) GetData() *GetAgentFilePreviewResponseBodyData {
	return s.Data
}

func (s *GetAgentFilePreviewResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetAgentFilePreviewResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAgentFilePreviewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentFilePreviewResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAgentFilePreviewResponseBody) SetCode(v string) *GetAgentFilePreviewResponseBody {
	s.Code = &v
	return s
}

func (s *GetAgentFilePreviewResponseBody) SetData(v *GetAgentFilePreviewResponseBodyData) *GetAgentFilePreviewResponseBody {
	s.Data = v
	return s
}

func (s *GetAgentFilePreviewResponseBody) SetHttpStatusCode(v int32) *GetAgentFilePreviewResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetAgentFilePreviewResponseBody) SetMessage(v string) *GetAgentFilePreviewResponseBody {
	s.Message = &v
	return s
}

func (s *GetAgentFilePreviewResponseBody) SetRequestId(v string) *GetAgentFilePreviewResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentFilePreviewResponseBody) SetSuccess(v bool) *GetAgentFilePreviewResponseBody {
	s.Success = &v
	return s
}

func (s *GetAgentFilePreviewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentFilePreviewResponseBodyData struct {
	// The plain text content of the previewed file.
	//
	// example:
	//
	// # Agent Files
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The path of the entry in the selected file space. Directory paths end with a forward slash (/).
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Indicates whether only a portion of the file content is returned.
	//
	// example:
	//
	// false
	Truncated *bool `json:"truncated,omitempty" xml:"truncated,omitempty"`
}

func (s GetAgentFilePreviewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFilePreviewResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAgentFilePreviewResponseBodyData) GetContent() *string {
	return s.Content
}

func (s *GetAgentFilePreviewResponseBodyData) GetPath() *string {
	return s.Path
}

func (s *GetAgentFilePreviewResponseBodyData) GetTruncated() *bool {
	return s.Truncated
}

func (s *GetAgentFilePreviewResponseBodyData) SetContent(v string) *GetAgentFilePreviewResponseBodyData {
	s.Content = &v
	return s
}

func (s *GetAgentFilePreviewResponseBodyData) SetPath(v string) *GetAgentFilePreviewResponseBodyData {
	s.Path = &v
	return s
}

func (s *GetAgentFilePreviewResponseBodyData) SetTruncated(v bool) *GetAgentFilePreviewResponseBodyData {
	s.Truncated = &v
	return s
}

func (s *GetAgentFilePreviewResponseBodyData) Validate() error {
	return dara.Validate(s)
}

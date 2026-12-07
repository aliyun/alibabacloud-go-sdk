// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFinishAttachmentsUploadTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *FinishAttachmentsUploadTaskResponseBodyData) *FinishAttachmentsUploadTaskResponseBody
	GetData() *FinishAttachmentsUploadTaskResponseBodyData
	SetRequestId(v string) *FinishAttachmentsUploadTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *FinishAttachmentsUploadTaskResponseBody
	GetSuccess() *bool
}

type FinishAttachmentsUploadTaskResponseBody struct {
	// The upload confirmation result object.
	//
	// This parameter is required.
	//
	// example:
	//
	// {}
	Data *FinishAttachmentsUploadTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID. You can use this ID to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was successful. A value of true indicates success.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s FinishAttachmentsUploadTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FinishAttachmentsUploadTaskResponseBody) GoString() string {
	return s.String()
}

func (s *FinishAttachmentsUploadTaskResponseBody) GetData() *FinishAttachmentsUploadTaskResponseBodyData {
	return s.Data
}

func (s *FinishAttachmentsUploadTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FinishAttachmentsUploadTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *FinishAttachmentsUploadTaskResponseBody) SetData(v *FinishAttachmentsUploadTaskResponseBodyData) *FinishAttachmentsUploadTaskResponseBody {
	s.Data = v
	return s
}

func (s *FinishAttachmentsUploadTaskResponseBody) SetRequestId(v string) *FinishAttachmentsUploadTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *FinishAttachmentsUploadTaskResponseBody) SetSuccess(v bool) *FinishAttachmentsUploadTaskResponseBody {
	s.Success = &v
	return s
}

func (s *FinishAttachmentsUploadTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FinishAttachmentsUploadTaskResponseBodyData struct {
}

func (s FinishAttachmentsUploadTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s FinishAttachmentsUploadTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *FinishAttachmentsUploadTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}

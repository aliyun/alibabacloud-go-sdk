// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateReferenceFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateReferenceFileResponseBody
	GetCode() *string
	SetData(v *CreateReferenceFileResponseBodyData) *CreateReferenceFileResponseBody
	GetData() *CreateReferenceFileResponseBodyData
	SetMessage(v string) *CreateReferenceFileResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateReferenceFileResponseBody
	GetRequestId() *string
}

type CreateReferenceFileResponseBody struct {
	// The BFF response code. The string `200` indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The reference file for which the upload task has been accepted.
	//
	// example:
	//
	// {"FileName":"knowledge.md"}
	Data *CreateReferenceFileResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The description of the BFF request result. This parameter may be empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 0000-ABCD-1234
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateReferenceFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateReferenceFileResponseBody) GoString() string {
	return s.String()
}

func (s *CreateReferenceFileResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateReferenceFileResponseBody) GetData() *CreateReferenceFileResponseBodyData {
	return s.Data
}

func (s *CreateReferenceFileResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateReferenceFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateReferenceFileResponseBody) SetCode(v string) *CreateReferenceFileResponseBody {
	s.Code = &v
	return s
}

func (s *CreateReferenceFileResponseBody) SetData(v *CreateReferenceFileResponseBodyData) *CreateReferenceFileResponseBody {
	s.Data = v
	return s
}

func (s *CreateReferenceFileResponseBody) SetMessage(v string) *CreateReferenceFileResponseBody {
	s.Message = &v
	return s
}

func (s *CreateReferenceFileResponseBody) SetRequestId(v string) *CreateReferenceFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateReferenceFileResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateReferenceFileResponseBodyData struct {
	// The name of the file for which the upload task has been accepted. You must query the final upload status.
	//
	// example:
	//
	// knowledge.md
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
}

func (s CreateReferenceFileResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateReferenceFileResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateReferenceFileResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *CreateReferenceFileResponseBodyData) SetFileName(v string) *CreateReferenceFileResponseBodyData {
	s.FileName = &v
	return s
}

func (s *CreateReferenceFileResponseBodyData) Validate() error {
	return dara.Validate(s)
}

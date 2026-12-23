// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionScanTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateSessionScanTaskResponseBody
	GetCode() *string
	SetDefinitionId(v string) *UpdateSessionScanTaskResponseBody
	GetDefinitionId() *string
	SetMessage(v string) *UpdateSessionScanTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateSessionScanTaskResponseBody
	GetRequestId() *string
	SetVersion(v int32) *UpdateSessionScanTaskResponseBody
	GetVersion() *int32
}

type UpdateSessionScanTaskResponseBody struct {
	// The business status code. A value of 200 indicates success. A backend error code, such as ERR.	- or InvalidParameter.*, indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The ID of the task definition, which is returned by the create or list task operation. The value is a positive integer in text format.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The error description. This parameter is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The current version of the task. When updating, pass the version number returned by the most recent query.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s UpdateSessionScanTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateSessionScanTaskResponseBody) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *UpdateSessionScanTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateSessionScanTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSessionScanTaskResponseBody) GetVersion() *int32 {
	return s.Version
}

func (s *UpdateSessionScanTaskResponseBody) SetCode(v string) *UpdateSessionScanTaskResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateSessionScanTaskResponseBody) SetDefinitionId(v string) *UpdateSessionScanTaskResponseBody {
	s.DefinitionId = &v
	return s
}

func (s *UpdateSessionScanTaskResponseBody) SetMessage(v string) *UpdateSessionScanTaskResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateSessionScanTaskResponseBody) SetRequestId(v string) *UpdateSessionScanTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSessionScanTaskResponseBody) SetVersion(v int32) *UpdateSessionScanTaskResponseBody {
	s.Version = &v
	return s
}

func (s *UpdateSessionScanTaskResponseBody) Validate() error {
	return dara.Validate(s)
}

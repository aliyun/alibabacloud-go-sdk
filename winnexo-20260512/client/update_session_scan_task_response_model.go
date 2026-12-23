// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSessionScanTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSessionScanTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSessionScanTaskResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSessionScanTaskResponseBody) *UpdateSessionScanTaskResponse
	GetBody() *UpdateSessionScanTaskResponseBody
}

type UpdateSessionScanTaskResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSessionScanTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSessionScanTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSessionScanTaskResponse) GoString() string {
	return s.String()
}

func (s *UpdateSessionScanTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSessionScanTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSessionScanTaskResponse) GetBody() *UpdateSessionScanTaskResponseBody {
	return s.Body
}

func (s *UpdateSessionScanTaskResponse) SetHeaders(v map[string]*string) *UpdateSessionScanTaskResponse {
	s.Headers = v
	return s
}

func (s *UpdateSessionScanTaskResponse) SetStatusCode(v int32) *UpdateSessionScanTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSessionScanTaskResponse) SetBody(v *UpdateSessionScanTaskResponseBody) *UpdateSessionScanTaskResponse {
	s.Body = v
	return s
}

func (s *UpdateSessionScanTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

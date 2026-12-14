// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSnapshotExpireTimeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSnapshotExpireTimeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSnapshotExpireTimeResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSnapshotExpireTimeResponseBody) *UpdateSnapshotExpireTimeResponse
	GetBody() *UpdateSnapshotExpireTimeResponseBody
}

type UpdateSnapshotExpireTimeResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSnapshotExpireTimeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSnapshotExpireTimeResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSnapshotExpireTimeResponse) GoString() string {
	return s.String()
}

func (s *UpdateSnapshotExpireTimeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSnapshotExpireTimeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSnapshotExpireTimeResponse) GetBody() *UpdateSnapshotExpireTimeResponseBody {
	return s.Body
}

func (s *UpdateSnapshotExpireTimeResponse) SetHeaders(v map[string]*string) *UpdateSnapshotExpireTimeResponse {
	s.Headers = v
	return s
}

func (s *UpdateSnapshotExpireTimeResponse) SetStatusCode(v int32) *UpdateSnapshotExpireTimeResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSnapshotExpireTimeResponse) SetBody(v *UpdateSnapshotExpireTimeResponseBody) *UpdateSnapshotExpireTimeResponse {
	s.Body = v
	return s
}

func (s *UpdateSnapshotExpireTimeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

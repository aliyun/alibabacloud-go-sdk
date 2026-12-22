// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateDerivedIndexesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchCreateDerivedIndexesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchCreateDerivedIndexesResponse
	GetStatusCode() *int32
	SetBody(v *BatchCreateDerivedIndexesResponseBody) *BatchCreateDerivedIndexesResponse
	GetBody() *BatchCreateDerivedIndexesResponseBody
}

type BatchCreateDerivedIndexesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchCreateDerivedIndexesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchCreateDerivedIndexesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesResponse) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchCreateDerivedIndexesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchCreateDerivedIndexesResponse) GetBody() *BatchCreateDerivedIndexesResponseBody {
	return s.Body
}

func (s *BatchCreateDerivedIndexesResponse) SetHeaders(v map[string]*string) *BatchCreateDerivedIndexesResponse {
	s.Headers = v
	return s
}

func (s *BatchCreateDerivedIndexesResponse) SetStatusCode(v int32) *BatchCreateDerivedIndexesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchCreateDerivedIndexesResponse) SetBody(v *BatchCreateDerivedIndexesResponseBody) *BatchCreateDerivedIndexesResponse {
	s.Body = v
	return s
}

func (s *BatchCreateDerivedIndexesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

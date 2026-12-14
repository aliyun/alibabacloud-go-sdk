// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransformDBInstanceToEcsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TransformDBInstanceToEcsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TransformDBInstanceToEcsResponse
	GetStatusCode() *int32
	SetBody(v *TransformDBInstanceToEcsResponseBody) *TransformDBInstanceToEcsResponse
	GetBody() *TransformDBInstanceToEcsResponseBody
}

type TransformDBInstanceToEcsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TransformDBInstanceToEcsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TransformDBInstanceToEcsResponse) String() string {
	return dara.Prettify(s)
}

func (s TransformDBInstanceToEcsResponse) GoString() string {
	return s.String()
}

func (s *TransformDBInstanceToEcsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TransformDBInstanceToEcsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TransformDBInstanceToEcsResponse) GetBody() *TransformDBInstanceToEcsResponseBody {
	return s.Body
}

func (s *TransformDBInstanceToEcsResponse) SetHeaders(v map[string]*string) *TransformDBInstanceToEcsResponse {
	s.Headers = v
	return s
}

func (s *TransformDBInstanceToEcsResponse) SetStatusCode(v int32) *TransformDBInstanceToEcsResponse {
	s.StatusCode = &v
	return s
}

func (s *TransformDBInstanceToEcsResponse) SetBody(v *TransformDBInstanceToEcsResponseBody) *TransformDBInstanceToEcsResponse {
	s.Body = v
	return s
}

func (s *TransformDBInstanceToEcsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

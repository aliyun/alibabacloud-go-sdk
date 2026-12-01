// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCloudDriveServiceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyCloudDriveServiceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyCloudDriveServiceResponse
	GetStatusCode() *int32
	SetBody(v *ModifyCloudDriveServiceResponseBody) *ModifyCloudDriveServiceResponse
	GetBody() *ModifyCloudDriveServiceResponseBody
}

type ModifyCloudDriveServiceResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyCloudDriveServiceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyCloudDriveServiceResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyCloudDriveServiceResponse) GoString() string {
	return s.String()
}

func (s *ModifyCloudDriveServiceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyCloudDriveServiceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyCloudDriveServiceResponse) GetBody() *ModifyCloudDriveServiceResponseBody {
	return s.Body
}

func (s *ModifyCloudDriveServiceResponse) SetHeaders(v map[string]*string) *ModifyCloudDriveServiceResponse {
	s.Headers = v
	return s
}

func (s *ModifyCloudDriveServiceResponse) SetStatusCode(v int32) *ModifyCloudDriveServiceResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyCloudDriveServiceResponse) SetBody(v *ModifyCloudDriveServiceResponseBody) *ModifyCloudDriveServiceResponse {
	s.Body = v
	return s
}

func (s *ModifyCloudDriveServiceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

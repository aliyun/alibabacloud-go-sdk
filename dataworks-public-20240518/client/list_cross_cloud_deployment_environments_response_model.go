// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentEnvironmentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossCloudDeploymentEnvironmentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossCloudDeploymentEnvironmentsResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossCloudDeploymentEnvironmentsResponseBody) *ListCrossCloudDeploymentEnvironmentsResponse
	GetBody() *ListCrossCloudDeploymentEnvironmentsResponseBody
}

type ListCrossCloudDeploymentEnvironmentsResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossCloudDeploymentEnvironmentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossCloudDeploymentEnvironmentsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentEnvironmentsResponse) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) GetBody() *ListCrossCloudDeploymentEnvironmentsResponseBody {
	return s.Body
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) SetHeaders(v map[string]*string) *ListCrossCloudDeploymentEnvironmentsResponse {
	s.Headers = v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) SetStatusCode(v int32) *ListCrossCloudDeploymentEnvironmentsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) SetBody(v *ListCrossCloudDeploymentEnvironmentsResponseBody) *ListCrossCloudDeploymentEnvironmentsResponse {
	s.Body = v
	return s
}

func (s *ListCrossCloudDeploymentEnvironmentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

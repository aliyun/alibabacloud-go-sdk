// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudImportPipelineRunItemsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListCrossCloudImportPipelineRunItemsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListCrossCloudImportPipelineRunItemsResponse
	GetStatusCode() *int32
	SetBody(v *ListCrossCloudImportPipelineRunItemsResponseBody) *ListCrossCloudImportPipelineRunItemsResponse
	GetBody() *ListCrossCloudImportPipelineRunItemsResponseBody
}

type ListCrossCloudImportPipelineRunItemsResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListCrossCloudImportPipelineRunItemsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListCrossCloudImportPipelineRunItemsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudImportPipelineRunItemsResponse) GoString() string {
	return s.String()
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) GetBody() *ListCrossCloudImportPipelineRunItemsResponseBody {
	return s.Body
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) SetHeaders(v map[string]*string) *ListCrossCloudImportPipelineRunItemsResponse {
	s.Headers = v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) SetStatusCode(v int32) *ListCrossCloudImportPipelineRunItemsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) SetBody(v *ListCrossCloudImportPipelineRunItemsResponseBody) *ListCrossCloudImportPipelineRunItemsResponse {
	s.Body = v
	return s
}

func (s *ListCrossCloudImportPipelineRunItemsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

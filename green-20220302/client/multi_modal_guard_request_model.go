// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMultiModalGuardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetService(v string) *MultiModalGuardRequest
	GetService() *string
	SetServiceParameters(v string) *MultiModalGuardRequest
	GetServiceParameters() *string
}

type MultiModalGuardRequest struct {
	// The moderation service category. Valid values:
	//
	// - query_security_check_pro: Pro edition of AI input content security detection.
	//
	// - response_security_check_pro: Pro edition of AI-generated content security detection.
	//
	// - img_query_security_check: AIGC input image security detection.
	//
	// - img_response_security_check: AIGC output image security detection.
	//
	// - text_img_mix_guard: Multimodal (text and image) security detection.
	//
	// - file_security_sync_check: AIGC input or output file security detection.
	//
	// - text_file_sec_sync_check: Multimodal (text and file) real-time security detection.
	//
	// example:
	//
	// query_security_check_pro
	Service *string `json:"Service,omitempty" xml:"Service,omitempty"`
	// The parameter set required for the moderation service, in JSON string format. The input parameter for text content is content (String), the input parameter for image content is imageUrls (JSONArray), and the input parameter for file content is fileUrls (JSONArray).
	//
	// example:
	//
	// - Text:
	//
	// {
	//
	//   "content": "test"
	//
	// }
	//
	// - Image:
	//
	// {
	//
	//   "imageUrls": ["https://example.com/image.png"]
	//
	// }
	//
	// - File:
	//
	// {
	//
	//   "fileUrls": ["https://example.com/file.pdf"]
	//
	// }
	ServiceParameters *string `json:"ServiceParameters,omitempty" xml:"ServiceParameters,omitempty"`
}

func (s MultiModalGuardRequest) String() string {
	return dara.Prettify(s)
}

func (s MultiModalGuardRequest) GoString() string {
	return s.String()
}

func (s *MultiModalGuardRequest) GetService() *string {
	return s.Service
}

func (s *MultiModalGuardRequest) GetServiceParameters() *string {
	return s.ServiceParameters
}

func (s *MultiModalGuardRequest) SetService(v string) *MultiModalGuardRequest {
	s.Service = &v
	return s
}

func (s *MultiModalGuardRequest) SetServiceParameters(v string) *MultiModalGuardRequest {
	s.ServiceParameters = &v
	return s
}

func (s *MultiModalGuardRequest) Validate() error {
	return dara.Validate(s)
}

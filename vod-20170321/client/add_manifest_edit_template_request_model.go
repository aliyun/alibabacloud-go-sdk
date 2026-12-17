// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddManifestEditTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *AddManifestEditTemplateRequest
	GetName() *string
	SetTemplates(v string) *AddManifestEditTemplateRequest
	GetTemplates() *string
}

type AddManifestEditTemplateRequest struct {
	// The name of the track template group.
	//
	// - Required.
	//
	// - The name must be 1 to 128 characters in length and can contain Chinese characters, letters, digits, underscores (_), number signs (#), hyphens (-), and spaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// add-multilang-tracks
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// example:
	//
	// [{"Name":"video-hd","Type":"Video","Container":{"Format":"m3u8"},"Video":{"Codec":"H.264","Bitrate":"4000"},"Status":1}]
	Templates *string `json:"Templates,omitempty" xml:"Templates,omitempty"`
}

func (s AddManifestEditTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s AddManifestEditTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddManifestEditTemplateRequest) GetName() *string {
	return s.Name
}

func (s *AddManifestEditTemplateRequest) GetTemplates() *string {
	return s.Templates
}

func (s *AddManifestEditTemplateRequest) SetName(v string) *AddManifestEditTemplateRequest {
	s.Name = &v
	return s
}

func (s *AddManifestEditTemplateRequest) SetTemplates(v string) *AddManifestEditTemplateRequest {
	s.Templates = &v
	return s
}

func (s *AddManifestEditTemplateRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVacancyDetectionSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImage(v string) *VacancyDetectionSyncRequest
	GetImage() *string
	SetType(v string) *VacancyDetectionSyncRequest
	GetType() *string
}

type VacancyDetectionSyncRequest struct {
	// The image to be detected. Only HTTPS image URLs that are publicly accessible are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://img.alicdn.com/shelf.jpg
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The image input type.
	//
	// This parameter is required.
	//
	// example:
	//
	// url
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s VacancyDetectionSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s VacancyDetectionSyncRequest) GoString() string {
	return s.String()
}

func (s *VacancyDetectionSyncRequest) GetImage() *string {
	return s.Image
}

func (s *VacancyDetectionSyncRequest) GetType() *string {
	return s.Type
}

func (s *VacancyDetectionSyncRequest) SetImage(v string) *VacancyDetectionSyncRequest {
	s.Image = &v
	return s
}

func (s *VacancyDetectionSyncRequest) SetType(v string) *VacancyDetectionSyncRequest {
	s.Type = &v
	return s
}

func (s *VacancyDetectionSyncRequest) Validate() error {
	return dara.Validate(s)
}

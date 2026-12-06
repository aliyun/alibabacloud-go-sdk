// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeBase interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *BrandKnowledgeBase
	GetCreatedAt() *int64
	SetDescription(v string) *BrandKnowledgeBase
	GetDescription() *string
	SetKnowledgeBaseId(v string) *BrandKnowledgeBase
	GetKnowledgeBaseId() *string
	SetName(v string) *BrandKnowledgeBase
	GetName() *string
	SetOfficialSiteUrl(v string) *BrandKnowledgeBase
	GetOfficialSiteUrl() *string
	SetProfile(v *BrandKnowledgeProfile) *BrandKnowledgeBase
	GetProfile() *BrandKnowledgeProfile
	SetQuestions(v []*BrandKnowledgeQuestion) *BrandKnowledgeBase
	GetQuestions() []*BrandKnowledgeQuestion
	SetStatus(v string) *BrandKnowledgeBase
	GetStatus() *string
	SetUpdatedAt(v int64) *BrandKnowledgeBase
	GetUpdatedAt() *int64
	SetVersion(v int64) *BrandKnowledgeBase
	GetVersion() *int64
}

type BrandKnowledgeBase struct {
	// The creation time, represented as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795658400000
	CreatedAt *int64 `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The profile of the brand or collection object.
	//
	// example:
	//
	// Provides software services to enterprises
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the brand knowledge base.
	//
	// example:
	//
	// bkb_example001
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The brand name.
	//
	// example:
	//
	// Example Technology
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The URL of the official brand website.
	//
	// example:
	//
	// https://example.com/
	OfficialSiteUrl *string `json:"OfficialSiteUrl,omitempty" xml:"OfficialSiteUrl,omitempty"`
	// The structured brand profile.
	Profile *BrandKnowledgeProfile `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The list of suggested questions for GEO monitoring.
	Questions []*BrandKnowledgeQuestion `json:"Questions,omitempty" xml:"Questions,omitempty" type:"Repeated"`
	// The status of the brand knowledge base.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The last update time, represented as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795658460000
	UpdatedAt *int64 `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// The record version number used to detect concurrent modifications.
	//
	// example:
	//
	// 2
	Version *int64 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s BrandKnowledgeBase) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeBase) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeBase) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *BrandKnowledgeBase) GetDescription() *string {
	return s.Description
}

func (s *BrandKnowledgeBase) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *BrandKnowledgeBase) GetName() *string {
	return s.Name
}

func (s *BrandKnowledgeBase) GetOfficialSiteUrl() *string {
	return s.OfficialSiteUrl
}

func (s *BrandKnowledgeBase) GetProfile() *BrandKnowledgeProfile {
	return s.Profile
}

func (s *BrandKnowledgeBase) GetQuestions() []*BrandKnowledgeQuestion {
	return s.Questions
}

func (s *BrandKnowledgeBase) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeBase) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *BrandKnowledgeBase) GetVersion() *int64 {
	return s.Version
}

func (s *BrandKnowledgeBase) SetCreatedAt(v int64) *BrandKnowledgeBase {
	s.CreatedAt = &v
	return s
}

func (s *BrandKnowledgeBase) SetDescription(v string) *BrandKnowledgeBase {
	s.Description = &v
	return s
}

func (s *BrandKnowledgeBase) SetKnowledgeBaseId(v string) *BrandKnowledgeBase {
	s.KnowledgeBaseId = &v
	return s
}

func (s *BrandKnowledgeBase) SetName(v string) *BrandKnowledgeBase {
	s.Name = &v
	return s
}

func (s *BrandKnowledgeBase) SetOfficialSiteUrl(v string) *BrandKnowledgeBase {
	s.OfficialSiteUrl = &v
	return s
}

func (s *BrandKnowledgeBase) SetProfile(v *BrandKnowledgeProfile) *BrandKnowledgeBase {
	s.Profile = v
	return s
}

func (s *BrandKnowledgeBase) SetQuestions(v []*BrandKnowledgeQuestion) *BrandKnowledgeBase {
	s.Questions = v
	return s
}

func (s *BrandKnowledgeBase) SetStatus(v string) *BrandKnowledgeBase {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeBase) SetUpdatedAt(v int64) *BrandKnowledgeBase {
	s.UpdatedAt = &v
	return s
}

func (s *BrandKnowledgeBase) SetVersion(v int64) *BrandKnowledgeBase {
	s.Version = &v
	return s
}

func (s *BrandKnowledgeBase) Validate() error {
	if s.Profile != nil {
		if err := s.Profile.Validate(); err != nil {
			return err
		}
	}
	if s.Questions != nil {
		for _, item := range s.Questions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

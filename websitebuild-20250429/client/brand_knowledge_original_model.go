// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeOriginal interface {
	dara.Model
	String() string
	GoString() string
	SetDownloadUrl(v string) *BrandKnowledgeOriginal
	GetDownloadUrl() *string
	SetExpiresAt(v int64) *BrandKnowledgeOriginal
	GetExpiresAt() *int64
}

type BrandKnowledgeOriginal struct {
	// The temporary download URL used to access the original document.
	//
	// example:
	//
	// https://example.com/download/example.pdf
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The expiration time of the temporary link, represented as a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795659000000
	ExpiresAt *int64 `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
}

func (s BrandKnowledgeOriginal) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeOriginal) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeOriginal) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *BrandKnowledgeOriginal) GetExpiresAt() *int64 {
	return s.ExpiresAt
}

func (s *BrandKnowledgeOriginal) SetDownloadUrl(v string) *BrandKnowledgeOriginal {
	s.DownloadUrl = &v
	return s
}

func (s *BrandKnowledgeOriginal) SetExpiresAt(v int64) *BrandKnowledgeOriginal {
	s.ExpiresAt = &v
	return s
}

func (s *BrandKnowledgeOriginal) Validate() error {
	return dara.Validate(s)
}

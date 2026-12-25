// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadControlFileTypeGroup interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *DownloadControlFileTypeGroup
	GetCategory() *string
	SetCount(v int32) *DownloadControlFileTypeGroup
	GetCount() *int32
	SetModel(v []*DownloadControlFileType) *DownloadControlFileTypeGroup
	GetModel() []*DownloadControlFileType
}

type DownloadControlFileTypeGroup struct {
	Category *string                    `json:"Category,omitempty" xml:"Category,omitempty"`
	Count    *int32                     `json:"Count,omitempty" xml:"Count,omitempty"`
	Model    []*DownloadControlFileType `json:"Model,omitempty" xml:"Model,omitempty" type:"Repeated"`
}

func (s DownloadControlFileTypeGroup) String() string {
	return dara.Prettify(s)
}

func (s DownloadControlFileTypeGroup) GoString() string {
	return s.String()
}

func (s *DownloadControlFileTypeGroup) GetCategory() *string {
	return s.Category
}

func (s *DownloadControlFileTypeGroup) GetCount() *int32 {
	return s.Count
}

func (s *DownloadControlFileTypeGroup) GetModel() []*DownloadControlFileType {
	return s.Model
}

func (s *DownloadControlFileTypeGroup) SetCategory(v string) *DownloadControlFileTypeGroup {
	s.Category = &v
	return s
}

func (s *DownloadControlFileTypeGroup) SetCount(v int32) *DownloadControlFileTypeGroup {
	s.Count = &v
	return s
}

func (s *DownloadControlFileTypeGroup) SetModel(v []*DownloadControlFileType) *DownloadControlFileTypeGroup {
	s.Model = v
	return s
}

func (s *DownloadControlFileTypeGroup) Validate() error {
	if s.Model != nil {
		for _, item := range s.Model {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

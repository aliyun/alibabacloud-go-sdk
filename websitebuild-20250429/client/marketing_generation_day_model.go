// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMarketingGenerationDay interface {
	dara.Model
	String() string
	GoString() string
	SetArticleTasks(v int64) *MarketingGenerationDay
	GetArticleTasks() *int64
	SetDate(v string) *MarketingGenerationDay
	GetDate() *string
	SetImageTasks(v int64) *MarketingGenerationDay
	GetImageTasks() *int64
	SetVideoTasks(v int64) *MarketingGenerationDay
	GetVideoTasks() *int64
}

type MarketingGenerationDay struct {
	// The number of article generation tasks on the day.
	//
	// example:
	//
	// 5
	ArticleTasks *int64 `json:"ArticleTasks,omitempty" xml:"ArticleTasks,omitempty"`
	// The statistical date. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-11-26
	Date *string `json:"Date,omitempty" xml:"Date,omitempty"`
	// The number of image generation tasks on the day.
	//
	// example:
	//
	// 2
	ImageTasks *int64 `json:"ImageTasks,omitempty" xml:"ImageTasks,omitempty"`
	// The number of video generation tasks on the day.
	//
	// example:
	//
	// 1
	VideoTasks *int64 `json:"VideoTasks,omitempty" xml:"VideoTasks,omitempty"`
}

func (s MarketingGenerationDay) String() string {
	return dara.Prettify(s)
}

func (s MarketingGenerationDay) GoString() string {
	return s.String()
}

func (s *MarketingGenerationDay) GetArticleTasks() *int64 {
	return s.ArticleTasks
}

func (s *MarketingGenerationDay) GetDate() *string {
	return s.Date
}

func (s *MarketingGenerationDay) GetImageTasks() *int64 {
	return s.ImageTasks
}

func (s *MarketingGenerationDay) GetVideoTasks() *int64 {
	return s.VideoTasks
}

func (s *MarketingGenerationDay) SetArticleTasks(v int64) *MarketingGenerationDay {
	s.ArticleTasks = &v
	return s
}

func (s *MarketingGenerationDay) SetDate(v string) *MarketingGenerationDay {
	s.Date = &v
	return s
}

func (s *MarketingGenerationDay) SetImageTasks(v int64) *MarketingGenerationDay {
	s.ImageTasks = &v
	return s
}

func (s *MarketingGenerationDay) SetVideoTasks(v int64) *MarketingGenerationDay {
	s.VideoTasks = &v
	return s
}

func (s *MarketingGenerationDay) Validate() error {
	return dara.Validate(s)
}

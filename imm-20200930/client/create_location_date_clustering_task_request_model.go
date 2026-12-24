// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLocationDateClusteringTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasetName(v string) *CreateLocationDateClusteringTaskRequest
	GetDatasetName() *string
	SetDateOptions(v *CreateLocationDateClusteringTaskRequestDateOptions) *CreateLocationDateClusteringTaskRequest
	GetDateOptions() *CreateLocationDateClusteringTaskRequestDateOptions
	SetLocationOptions(v *CreateLocationDateClusteringTaskRequestLocationOptions) *CreateLocationDateClusteringTaskRequest
	GetLocationOptions() *CreateLocationDateClusteringTaskRequestLocationOptions
	SetNotification(v *Notification) *CreateLocationDateClusteringTaskRequest
	GetNotification() *Notification
	SetProjectName(v string) *CreateLocationDateClusteringTaskRequest
	GetProjectName() *string
	SetTags(v map[string]interface{}) *CreateLocationDateClusteringTaskRequest
	GetTags() map[string]interface{}
	SetUserData(v string) *CreateLocationDateClusteringTaskRequest
	GetUserData() *string
}

type CreateLocationDateClusteringTaskRequest struct {
	// The name of the dataset. For more information about how to obtain the dataset name, see [Create a dataset](https://help.aliyun.com/document_detail/478160.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-dataset
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	// The date clustering settings.
	//
	// 	Notice: Adjusting these settings also affects existing spatiotemporal clusters in your dataset.
	//
	// This parameter is required.
	DateOptions *CreateLocationDateClusteringTaskRequestDateOptions `json:"DateOptions,omitempty" xml:"DateOptions,omitempty" type:"Struct"`
	// The location clustering settings.
	//
	// 	Notice: Adjusting these settings also affects existing spatiotemporal clusters in your dataset.
	//
	// This parameter is required.
	LocationOptions *CreateLocationDateClusteringTaskRequestLocationOptions `json:"LocationOptions,omitempty" xml:"LocationOptions,omitempty" type:"Struct"`
	// The message notification configuration. For more information, see Notification. For more information about the format of asynchronous notification messages, see [Asynchronous notification message format](https://help.aliyun.com/document_detail/2743997.html).
	Notification *Notification `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The custom tags used to search for and filter asynchronous tasks.
	//
	// example:
	//
	// {
	//
	//       "User": "Jane"
	//
	// }
	Tags map[string]interface{} `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The custom user information. This information is returned in asynchronous message notifications to help you associate and process message notifications in your system. The maximum length is 2,048 bytes.
	//
	// example:
	//
	// test-data
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s CreateLocationDateClusteringTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLocationDateClusteringTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateLocationDateClusteringTaskRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *CreateLocationDateClusteringTaskRequest) GetDateOptions() *CreateLocationDateClusteringTaskRequestDateOptions {
	return s.DateOptions
}

func (s *CreateLocationDateClusteringTaskRequest) GetLocationOptions() *CreateLocationDateClusteringTaskRequestLocationOptions {
	return s.LocationOptions
}

func (s *CreateLocationDateClusteringTaskRequest) GetNotification() *Notification {
	return s.Notification
}

func (s *CreateLocationDateClusteringTaskRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateLocationDateClusteringTaskRequest) GetTags() map[string]interface{} {
	return s.Tags
}

func (s *CreateLocationDateClusteringTaskRequest) GetUserData() *string {
	return s.UserData
}

func (s *CreateLocationDateClusteringTaskRequest) SetDatasetName(v string) *CreateLocationDateClusteringTaskRequest {
	s.DatasetName = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetDateOptions(v *CreateLocationDateClusteringTaskRequestDateOptions) *CreateLocationDateClusteringTaskRequest {
	s.DateOptions = v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetLocationOptions(v *CreateLocationDateClusteringTaskRequestLocationOptions) *CreateLocationDateClusteringTaskRequest {
	s.LocationOptions = v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetNotification(v *Notification) *CreateLocationDateClusteringTaskRequest {
	s.Notification = v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetProjectName(v string) *CreateLocationDateClusteringTaskRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetTags(v map[string]interface{}) *CreateLocationDateClusteringTaskRequest {
	s.Tags = v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) SetUserData(v string) *CreateLocationDateClusteringTaskRequest {
	s.UserData = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequest) Validate() error {
	if s.DateOptions != nil {
		if err := s.DateOptions.Validate(); err != nil {
			return err
		}
	}
	if s.LocationOptions != nil {
		if err := s.LocationOptions.Validate(); err != nil {
			return err
		}
	}
	if s.Notification != nil {
		if err := s.Notification.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateLocationDateClusteringTaskRequestDateOptions struct {
	// The maximum allowed interval in days within a single spatiotemporal cluster. Valid values: 0 to 99999.
	//
	// For example, a user has photos taken on March 4 to 5 and March 7, but no photos on March 6. If you assume that March 4 to 7 should belong to the same trip, set this field to 1. This allows a 1-day gap such as March 6 to be classified into the same spatiotemporal cluster.
	//
	// Recommended values: 0 to 3.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	GapDays *int64 `json:"GapDays,omitempty" xml:"GapDays,omitempty"`
	// The maximum number of days contained in a single spatiotemporal cluster. Valid values: 1 to 99999. Clusters with more days than this value are not detected or stored.
	//
	// For example, if a user takes photos in a place for more than 15 consecutive days, the place is likely a residence rather than a travel destination. If you do not want this period and location to be included in the spatiotemporal clusters, set this parameter to 15.
	//
	// This parameter is required.
	//
	// example:
	//
	// 15
	MaxDays *int64 `json:"MaxDays,omitempty" xml:"MaxDays,omitempty"`
	// The minimum number of days contained in a single spatiotemporal cluster. Valid values: 1 to 99999. Clusters with fewer days than this value are not detected or stored.
	//
	// For example, if you do not want the generated clusters to include one-day trips, set this parameter to 2.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	MinDays *int64 `json:"MinDays,omitempty" xml:"MinDays,omitempty"`
}

func (s CreateLocationDateClusteringTaskRequestDateOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateLocationDateClusteringTaskRequestDateOptions) GoString() string {
	return s.String()
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) GetGapDays() *int64 {
	return s.GapDays
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) GetMaxDays() *int64 {
	return s.MaxDays
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) GetMinDays() *int64 {
	return s.MinDays
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) SetGapDays(v int64) *CreateLocationDateClusteringTaskRequestDateOptions {
	s.GapDays = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) SetMaxDays(v int64) *CreateLocationDateClusteringTaskRequestDateOptions {
	s.MaxDays = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) SetMinDays(v int64) *CreateLocationDateClusteringTaskRequestDateOptions {
	s.MinDays = &v
	return s
}

func (s *CreateLocationDateClusteringTaskRequestDateOptions) Validate() error {
	return dara.Validate(s)
}

type CreateLocationDateClusteringTaskRequestLocationOptions struct {
	// The list of administrative levels for clustering. Multiple values are supported.
	//
	// For example, a user uploads photos taken in Hangzhou from March 3 to March 5 and photos taken in Jiaxing from March 6 to March 8. If this parameter is set to `["city", "province"]`, the generated spatiotemporal clusters include:
	//
	// - March 3 to March 5, Hangzhou
	//
	// - March 6 to March 8, Jiaxing
	//
	// - March 3 to March 8, Zhejiang
	//
	// This parameter is required.
	LocationDateClusterLevels []*string `json:"LocationDateClusterLevels,omitempty" xml:"LocationDateClusterLevels,omitempty" type:"Repeated"`
}

func (s CreateLocationDateClusteringTaskRequestLocationOptions) String() string {
	return dara.Prettify(s)
}

func (s CreateLocationDateClusteringTaskRequestLocationOptions) GoString() string {
	return s.String()
}

func (s *CreateLocationDateClusteringTaskRequestLocationOptions) GetLocationDateClusterLevels() []*string {
	return s.LocationDateClusterLevels
}

func (s *CreateLocationDateClusteringTaskRequestLocationOptions) SetLocationDateClusterLevels(v []*string) *CreateLocationDateClusteringTaskRequestLocationOptions {
	s.LocationDateClusterLevels = v
	return s
}

func (s *CreateLocationDateClusteringTaskRequestLocationOptions) Validate() error {
	return dara.Validate(s)
}

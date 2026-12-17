// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPipelineOssSource interface {
	dara.Model
	String() string
	GoString() string
	SetFormat(v string) *PipelineOssSource
	GetFormat() *string
	SetFormatOptions(v map[string]interface{}) *PipelineOssSource
	GetFormatOptions() map[string]interface{}
	SetRegion(v string) *PipelineOssSource
	GetRegion() *string
	SetRoleArn(v string) *PipelineOssSource
	GetRoleArn() *string
	SetUri(v string) *PipelineOssSource
	GetUri() *string
}

type PipelineOssSource struct {
	// The OSS data format. `media` represents audio and video, and `mcap` represents MCAP. Each file generates one record. `lerobot` represents LeRobot. Each episode generates one record. The server identifies v2.1 or v3.0 based on `codebase_version` in `meta/info.json` and supports mixed import of both versions.
	//
	// example:
	//
	// lerobot
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
	// Optional. All formats currently use the default import rules. Omit `formatOptions` or pass an empty object `{}`. Passing a non-empty object or other JSON type returns a parameter error. Query pipelines omit empty configurations.
	//
	// example:
	//
	// {}
	FormatOptions map[string]interface{} `json:"formatOptions,omitempty" xml:"formatOptions,omitempty"`
	// The region where the OSS bucket resides.
	//
	// example:
	//
	// cn-beijing
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ARN of the RAM role used to access OSS. The role must belong to the current authenticated account and have the required OSS access permissions for the target data.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/oss-reader
	RoleArn *string `json:"roleArn,omitempty" xml:"roleArn,omitempty"`
	// The OSS address in the format `oss://<bucket>/<path>`.
	//
	// - `media` and `mcap` support a single file or a directory ending with `/`. Directories match only files at the current level and do not recursively scan subdirectories. Audio and video addresses must not contain `?` or `#`. File extensions are case-insensitive. MCAP file names must end with lowercase `.mcap`.
	//
	// - `lerobot` supports a single dataset package directory or a parent directory. When a parent directory is specified, only dataset packages in its immediate subdirectories are checked.
	//
	// example:
	//
	// oss://example-bucket/robot-datasets/example/
	Uri *string `json:"uri,omitempty" xml:"uri,omitempty"`
}

func (s PipelineOssSource) String() string {
	return dara.Prettify(s)
}

func (s PipelineOssSource) GoString() string {
	return s.String()
}

func (s *PipelineOssSource) GetFormat() *string {
	return s.Format
}

func (s *PipelineOssSource) GetFormatOptions() map[string]interface{} {
	return s.FormatOptions
}

func (s *PipelineOssSource) GetRegion() *string {
	return s.Region
}

func (s *PipelineOssSource) GetRoleArn() *string {
	return s.RoleArn
}

func (s *PipelineOssSource) GetUri() *string {
	return s.Uri
}

func (s *PipelineOssSource) SetFormat(v string) *PipelineOssSource {
	s.Format = &v
	return s
}

func (s *PipelineOssSource) SetFormatOptions(v map[string]interface{}) *PipelineOssSource {
	s.FormatOptions = v
	return s
}

func (s *PipelineOssSource) SetRegion(v string) *PipelineOssSource {
	s.Region = &v
	return s
}

func (s *PipelineOssSource) SetRoleArn(v string) *PipelineOssSource {
	s.RoleArn = &v
	return s
}

func (s *PipelineOssSource) SetUri(v string) *PipelineOssSource {
	s.Uri = &v
	return s
}

func (s *PipelineOssSource) Validate() error {
	return dara.Validate(s)
}

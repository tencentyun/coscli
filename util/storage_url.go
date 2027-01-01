package util

import (
	"fmt"
	"github.com/tencentyun/cos-go-sdk-v5"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

// StorageUrl is an interface that represents a URL for storage operations.
type StorageUrl interface {
	IsCosUrl() bool
	IsFileUrl() bool
	ToString() string
	UpdateUrlStr(newUrlStr string)
}

// CosUrl represents the URL for an object in a COS (Cloud Object Storage) system.
type CosUrl struct {
	urlStr string
	Bucket string
	Object string
}

// FileUrl represents the URL of a file in the COS service.
type FileUrl struct {
	urlStr string
}

// IsCosUrl checks if the provided URL is a COS URL.
func (cu CosUrl) IsCosUrl() bool {
	return true
}

// IsFileUrl checks if the provided URL is a Local URL.
func (cu CosUrl) IsFileUrl() bool {
	return false
}

// ToString converts the CosUrl to a string representation.
func (cu CosUrl) ToString() string {
	if cu.Object == "" {
		return fmt.Sprintf("%s%s", SchemePrefix, cu.Bucket)
	}
	return fmt.Sprintf("%s%s/%s", SchemePrefix, cu.Bucket, cu.Object)
}

// UpdateUrlStr updates the URL string of a CosUrl instance and
// subsequently parses the bucket and object associated with the URL.
func (cu *CosUrl) UpdateUrlStr(urlStr string) {
	cu.urlStr = urlStr
	cu.parseBucketObject()
}

// IsCosUrl checks if a FileUrl instance represents a CosUrl.
// This implementation always returns false for FileUrl.
func (fu FileUrl) IsCosUrl() bool {
	return false
}

// IsFileUrl checks if a FileUrl instance represents a file URL.
// This implementation always returns true for FileUrl.
func (fu FileUrl) IsFileUrl() bool {
	return true
}

// ToString converts the FileUrl structure to its URL string representation.
func (fu FileUrl) ToString() string {
	return fu.urlStr
}

// UpdateUrlStr updates the URL string of a FileUrl instance.
func (fu *FileUrl) UpdateUrlStr(urlStr string) {
	fu.urlStr = urlStr
}

// Init initializes a CosUrl instance using the provided URL string and
// performs validation by parsing the bucket/object and checking their correctness.
// Returns an error if parsing or validation fails.
func (cu *CosUrl) Init(urlStr string) error {
	cu.urlStr = urlStr
	if err := cu.parseBucketObject(); err != nil {
		return err
	}
	if err := cu.checkBucketObject(); err != nil {
		return err
	}
	return nil
}

func (cu *CosUrl) parseBucketObject() error {
	path := cu.urlStr
	if strings.HasPrefix(strings.ToLower(path), SchemePrefix) {
		path = string(path[len(SchemePrefix):])
	} else {
		if strings.HasPrefix(path, "/") {
			path = string(path[1:])
		}
	}
	sli := strings.SplitN(path, "/", 2)
	cu.Bucket = sli[0]
	if len(sli) > 1 {
		cu.Object = sli[1]
	}
	return nil
}

func (cu *CosUrl) checkBucketObject() error {
	if cu.Bucket == "" && cu.Object != "" {
		return fmt.Errorf("invalid cos url: %s, miss bucket", cu.urlStr)
	}
	return nil
}

// Init initializes a FileUrl instance using the provided URL string.
// If the URL string starts with "~/", it expands it to the current
// user's home directory path. If the home directory cannot be determined,
// it returns an error. Otherwise, it updates the FileUrl's URL string.
func (fu *FileUrl) Init(urlStr string) error {
	if len(urlStr) >= 2 && urlStr[:2] == "~"+string(os.PathSeparator) {
		homeDir := currentHomeDir()
		if homeDir != "" {
			urlStr = strings.Replace(urlStr, "~", homeDir, 1)
		} else {
			return fmt.Errorf("current home dir is empty")
		}
	}
	fu.urlStr = urlStr
	return nil
}

func currentHomeDir() string {
	homeDir := ""
	homeDrive := os.Getenv("HOMEDRIVE")
	homePath := os.Getenv("HOMEPATH")
	if runtime.GOOS == "windows" && homeDrive != "" && homePath != "" {
		homeDir = homeDrive + string(os.PathSeparator) + homePath
	}

	if homeDir != "" {
		return homeDir
	}

	usr, _ := user.Current()
	if usr != nil {
		homeDir = usr.HomeDir
	} else {
		homeDir = os.Getenv("HOME")
	}
	return homeDir
}

// FormatUrl takes a URL string as input and determines whether it should
// be treated as a CosUrl or a FileUrl. If the URL starts with a specific
// scheme prefix (e.g., "cos://"), it is treated as a CosUrl. If not,
// it is treated as a FileUrl. The function initializes the corresponding
// object (CosUrl or FileUrl) and returns it. In case of any initialization
// errors, it returns an error.
func FormatUrl(urlStr string) (StorageUrl, error) {
	if strings.HasPrefix(strings.ToLower(urlStr), SchemePrefix) {
		var CosUrl CosUrl
		if err := CosUrl.Init(urlStr); err != nil {
			return nil, err
		}
		return &CosUrl, nil
	}
	var FileUrl FileUrl
	if err := FileUrl.Init(urlStr); err != nil {
		return nil, err
	}
	return &FileUrl, nil
}

func getCosUrl(bucket string, object string) string {
	cosUrl := CosUrl{
		Bucket: bucket,
		Object: object,
	}
	return cosUrl.ToString()
}

// FormatUploadPath 格式化上传操作cos路径及local路径
func FormatUploadPath(fileUrl StorageUrl, cosUrl StorageUrl, fo *FileOperations) error {
	localPath := filepath.FromSlash(fileUrl.ToString())
	if localPath == "" {
		return fmt.Errorf("localPath is empty")
	}

	// 获取本地文件/文件夹信息
	localPathInfo, err := os.Stat(localPath)
	if err != nil {
		return err
	}

	if localPathInfo.IsDir() && !fo.Operation.Recursive {
		return fmt.Errorf("localPath:%v is dir, please use --recursive option", localPath)
	}

	cosPath := cosUrl.(*CosUrl).Object
	// 若local路径若不以路径分隔符结尾 且 cos路径以路径分隔符结尾，则需将local路径的最终文件夹拼接至cos路径最后，并给local路径补充路径分隔符
	if !strings.HasSuffix(localPath, string(filepath.Separator)) && strings.HasSuffix(cosPath, "/") {
		fileName := filepath.Base(localPath)
		// cos路径拼接文件夹名
		cosPath += fileName
	}

	// 格式化本地文件夹
	if fo.Operation.Recursive && localPathInfo.IsDir() && !strings.HasSuffix(localPath, string(filepath.Separator)) {
		localPath += string(filepath.Separator)
	}

	// cos路径格式化
	if fo.Operation.Recursive && localPathInfo.IsDir() && !strings.HasSuffix(cosPath, CosSeparator) && cosPath != "" {
		cosPath += CosSeparator
	}

	fileUrl.UpdateUrlStr(localPath)
	cosUrl.UpdateUrlStr(SchemePrefix + cosUrl.(*CosUrl).Bucket + CosSeparator + cosPath)
	return nil
}

// FormatDownloadPath 格式化下载操作cos路径及local路径
func FormatDownloadPath(cosUrl StorageUrl, fileUrl StorageUrl, fo *FileOperations, c *cos.Client) error {
	localPath := fileUrl.ToString()
	if localPath == "" {
		return fmt.Errorf("localPath is empty")
	}

	cosPath := cosUrl.(*CosUrl).Object

	if (cosPath == "" || strings.HasSuffix(cosPath, CosSeparator)) && !fo.Operation.Recursive {
		return fmt.Errorf("cosPath:%v is dir, please use --recursive option", cosPath)
	}

	var err error
	isDir := false
	if fo.Operation.Recursive {
		// 判断cosPath是否是文件夹
		isDir, err = CheckCosPathType(c, cosPath, 1, fo)
		if err != nil {
			return err
		}

		if !isDir && strings.HasSuffix(cosPath, CosSeparator) {
			return fmt.Errorf("cos dir not found:%s", cosPath)
		}
	}

	if !isDir {
		// IsExist/HEAD 请求发往下载源桶（c）。是否携带 versionId 由桶类型与是否显式指定决定。
		// OFS 桶不接受 versionId，需与后续 Download 的处理保持一致。
		var fileExist bool
		if needCarryVersionId(fo.BucketType, fo.Operation.VersionId) {
			fileExist, err = CheckCosObjectExist(c, cosPath, fo.Operation.VersionId)
		} else {
			fileExist, err = CheckCosObjectExist(c, cosPath)
		}
		if err != nil {
			return err
		}
		if !fileExist {
			return fmt.Errorf("cos object not found:%s", cosPath)
		}
	} else if fo.Operation.VersionId != "" {
		return fmt.Errorf("designated version download is available for single file use only")
	}

	// cos路径不以路径分隔符结尾，且local路径以路径分隔符结尾，则需将cos最后一位 文件/文件夹名 拼接至local路径后
	if cosPath != "" && !strings.HasSuffix(cosPath, CosSeparator) && strings.HasSuffix(localPath, string(filepath.Separator)) {
		objectName := filepath.Base(cosPath)
		localPath += objectName
	}

	// 格式化本地文件夹
	if fo.Operation.Recursive && isDir && !strings.HasSuffix(localPath, string(filepath.Separator)) {
		localPath += string(filepath.Separator)
	}

	// 创建本地文件夹
	if !isDir {
		// cos路径不是dir，则local路径只创建文件前面的路径
		localDir := filepath.Dir(localPath)
		if err := os.MkdirAll(localDir, 0755); err != nil {
			return fmt.Errorf("mkdir %s failed:%v", localPath, err)
		}
	} else {
		// cos路径是dir，则local路径创建全路径
		if strings.HasSuffix(localPath, string(filepath.Separator)) {
			if err := os.MkdirAll(localPath, 0755); err != nil {
				return fmt.Errorf("mkdir %s failed:%v", localPath, err)
			}
		}
	}

	// 格式化cos路径
	if fo.Operation.Recursive && isDir && !strings.HasSuffix(cosPath, CosSeparator) && cosPath != "" {
		cosPath += CosSeparator
	}

	fileUrl.UpdateUrlStr(localPath)
	cosUrl.UpdateUrlStr(SchemePrefix + cosUrl.(*CosUrl).Bucket + CosSeparator + cosPath)

	return nil
}

// FormatCopyPath 格式化copy操作src路径及dest路径
func FormatCopyPath(srcUrl StorageUrl, destUrl StorageUrl, fo *FileOperations, srcClient *cos.Client) error {
	srcPath := srcUrl.(*CosUrl).Object
	destPath := destUrl.(*CosUrl).Object
	if (srcPath == "" || strings.HasSuffix(srcPath, CosSeparator)) && !fo.Operation.Recursive {
		return fmt.Errorf("srcPath:%v is dir, please use --recursive option", srcPath)
	}

	var err error
	isDir := false
	if fo.Operation.Recursive {
		// 判断src路径是否是文件夹
		isDir, err = CheckCosPathType(srcClient, srcPath, 1, fo)
		if err != nil {
			return err
		}
		if !isDir && strings.HasSuffix(srcPath, CosSeparator) {
			return fmt.Errorf("src cos dir not found:%s", srcPath)
		}
	}

	if !isDir {
		// IsExist/HEAD 请求发往源桶（srcClient）。是否携带 versionId 由源桶类型与是否显式指定决定。
		var fileExist bool
		var err error
		if needCarryVersionId(fo.BucketType, fo.Operation.VersionId) {
			fileExist, err = CheckCosObjectExist(srcClient, srcPath, fo.Operation.VersionId)
		} else {
			fileExist, err = CheckCosObjectExist(srcClient, srcPath)
		}
		if err != nil {
			return err
		}
		if !fileExist {
			return fmt.Errorf("src cos object not found:%s", srcPath)
		}
	} else if fo.Operation.VersionId != "" {
		return fmt.Errorf("designated version download is available for single file use only")
	}

	// src路径不以路径分隔符结尾，且dest路径以路径分隔符结尾，则需将src最后一位 文件/文件夹名 拼接至dest路径后
	if srcPath != "" && !strings.HasSuffix(srcPath, CosSeparator) && strings.HasSuffix(destPath, CosSeparator) {
		objectName := filepath.Base(srcPath)
		destPath += objectName
	}

	// 格式化dest路径
	if destPath != "" && fo.Operation.Recursive && isDir && !strings.HasSuffix(destPath, CosSeparator) {
		destPath += CosSeparator
	}

	// 格式化src路径
	if fo.Operation.Recursive && isDir && !strings.HasSuffix(srcPath, CosSeparator) && srcPath != "" {
		srcPath += CosSeparator
	}

	// 更新路径
	srcUrl.UpdateUrlStr(SchemePrefix + srcUrl.(*CosUrl).Bucket + CosSeparator + srcPath)
	destUrl.UpdateUrlStr(SchemePrefix + destUrl.(*CosUrl).Bucket + CosSeparator + destPath)

	return nil
}

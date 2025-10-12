package app

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"

	"github.com/pkg/sftp"
)

func RunScp(password string, source string, target string, port int, recursive bool) error {
	reg := regexp.MustCompile(`^([^:@\s]+)@([^:@\s]+):([^\s]+)$`)

	srcSplit := reg.FindStringSubmatch(source)
	tgtSplit := reg.FindStringSubmatch(target)
	if len(srcSplit) == 0 && len(tgtSplit) == 4 {
		// upload
		localFile := source
		user := tgtSplit[1]
		host := tgtSplit[2]
		remoteFile := tgtSplit[3]

		err := Upload(user, password, host, port, localFile, remoteFile, recursive)
		if err != nil {
			return fmt.Errorf("upload file error: %w", err)
		}
	} else if len(srcSplit) == 4 && len(tgtSplit) == 0 {
		// download
		user := srcSplit[1]
		host := srcSplit[2]
		remoteFile := srcSplit[3]
		localFile := target

		err := Download(user, password, host, port, remoteFile, localFile, recursive)
		if err != nil {
			return fmt.Errorf("download file error: %w", err)
		}
	} else if len(srcSplit) == 0 || len(tgtSplit) == 0 {
		return fmt.Errorf("one of the source and target must be a remote address")
	} else if len(srcSplit) == 4 && len(tgtSplit) == 4 {
		return fmt.Errorf("one of the source and target must be a local address")
	}
	return nil
}

func sftpClient(user string, password string, host string, port int) (*sftp.Client, error) {
	client, err := sshConnect(user, password, host, port)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %w", err)
	}

	return sftp.NewClient(client)
}

func Download(user string, password string, host string, port int,
	remoteFile string, localFile string, recursive bool) error {
	sftp, err := sftpClient(user, password, host, port)
	if err != nil {
		return fmt.Errorf("sftp client error: %w", err)
	}
	defer sftp.Close()

	stat, err := sftp.Stat(remoteFile)
	if err != nil {
		return fmt.Errorf("sftp client stat error: %w", err)
	}
	if recursive {
		// download recursive directory
		if err := DownloadDir(sftp, remoteFile, localFile, stat.Mode()); err != nil {
			return fmt.Errorf("download directory error: %w", err)
		}
		return nil
	} else {
		// download single file
		if _, err := DownloadFile(sftp, remoteFile, localFile, stat.Mode()); err != nil {
			return fmt.Errorf("download file error: %w", err)
		}
		return nil
	}
}

func DownloadDir(sftp *sftp.Client, remoteFile string, localFile string, mode os.FileMode) error {
	source, err := sftp.ReadDir(remoteFile)
	if err != nil {
		return fmt.Errorf("sftp client read dir error: %w", err)
	}
	// create local directory
	if err := os.MkdirAll(localFile, mode.Perm()); err != nil {
		return fmt.Errorf("create local directory error: %w", err)
	}
	// download files in directory
	for _, fileInfo := range source {
		if fileInfo.IsDir() {
			if err := DownloadDir(sftp, remoteFile+"/"+fileInfo.Name(), localFile+"/"+fileInfo.Name(), fileInfo.Mode()); err != nil {
				return fmt.Errorf("download directory error: %w", err)
			}
		} else {
			if _, err := DownloadFile(sftp, remoteFile+"/"+fileInfo.Name(), localFile+"/"+fileInfo.Name(), fileInfo.Mode()); err != nil {
				return fmt.Errorf("download file error: %w", err)
			}
		}
	}
	return nil
}

func DownloadFile(sftp *sftp.Client, remoteFile string, localFile string, mode os.FileMode) (int, error) {
	source, err := sftp.Open(remoteFile)
	if err != nil {
		return -1, fmt.Errorf("sftp client open file error: %w", err)
	}
	defer source.Close()

	target, err := os.OpenFile(localFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, mode.Perm())
	if err != nil {
		return -1, fmt.Errorf("open local file error: %w", err)
	}
	defer target.Close()

	n, err := io.Copy(target, source)
	if err != nil {
		return -1, fmt.Errorf("write file error: %w", err)
	}
	return int(n), nil
}

func Upload(user string, password string, host string, port int,
	localFile string, remoteFileName string, recursive bool) error {

	file, err := os.Open(localFile)
	if nil != err {
		return fmt.Errorf("open local file failed: %w", err)
	}
	defer file.Close()

	sftp, err := sftpClient(user, password, host, port)
	if err != nil {
		return fmt.Errorf("sftp client error: %w", err)
	}
	defer sftp.Close()

	if recursive {
		// upload recursive directory
		return UploadDir(sftp, localFile, remoteFileName)
	} else {
		// upload single file
		return UploadFile(sftp, localFile, remoteFileName)
	}
}

func UploadDir(sftp *sftp.Client, localFile string, remoteFile string) error {
	dir, err := os.ReadDir(localFile)
	if nil != err {
		return fmt.Errorf("read local directory failed: %w", err)
	}
	// create remote directory
	if err := sftp.MkdirAll(remoteFile); err != nil {
		return fmt.Errorf("create remote directory failed: %w", err)
	}
	// upload files in directory
	for _, fileInfo := range dir {
		if fileInfo.IsDir() {
			if err := UploadDir(sftp, localFile+"/"+fileInfo.Name(), remoteFile+"/"+fileInfo.Name()); err != nil {
				return fmt.Errorf("upload directory error: %w", err)
			}
		} else {
			if err := UploadFile(sftp, localFile+"/"+fileInfo.Name(), remoteFile+"/"+fileInfo.Name()); err != nil {
				return fmt.Errorf("upload file error: %w", err)
			}
		}
	}

	return nil
}
func UploadFile(sftp *sftp.Client, localFile string, remoteFile string) error {
	ftpFile, err := sftp.Create(remoteFile)
	if nil != err {
		return fmt.Errorf("create remote path failed: %w", err)
	}
	defer ftpFile.Close()

	file, err := os.Open(localFile)
	if nil != err {
		return fmt.Errorf("open local file failed: %w", err)
	}
	defer file.Close()

	fileByte, err := io.ReadAll(file)
	if nil != err {
		return fmt.Errorf("read local file failed: %w", err)
	}

	_, err = ftpFile.Write(fileByte)
	if nil != err {
		return fmt.Errorf("write remote file failed: %w", err)
	}

	perm := permOfFile(localFile)

	if err := ftpFile.Chmod(os.FileMode(perm)); err != nil {
		return fmt.Errorf("chmod remote file failed: %w", err)
	}
	return nil

}

func permOfFile(localFile string) fs.FileMode {
	// base := filepath.Base(localFile)
	// switch base {
	// case "configure":
	// 	return 0755
	// default:
	// 	fileExt := filepath.Ext(base)
	// 	switch fileExt {
	// 	case ".sh":
	// 	case "configure":
	// 		return 0755
	// 	}
	// }
	// stat, _ := os.Stat(localFile)
	// oriPerm := stat.Mode().Perm()
	// // if oriPerm is executable, set 0755
	// if oriPerm&0100 != 0 {
	// 	return 0755
	// }
	// return 0644
	return 0755
}

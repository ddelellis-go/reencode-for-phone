package main
import (
	"bytes"
	"fmt"
	"regexp"
	"os"
	"github.com/ddelellis-pkg/cmd"
	"github.com/ddelellis-pkg/debugger"
	"github.com/ddelellis-pkg/parsejson"
	"github.com/ddelellis-pkg/capturegroups"
	"strings"
	"strconv"
	"os/exec"
	"golang.org/x/term"
)


var (
	BOM = []byte{239, 187, 191}
	filePath *regexp.Regexp
	uid, gid int
	mode os.FileMode
	stdArgs = strings.Fields("-loglevel error -c:a aac -vbr 5 -map_metadata 0 -vn")
	tempDir string
)

func getSrcStat(conf map[string]string) (err error) {
	var tmp uint64

	if tmp, err = strconv.ParseUint(conf["mode"], 10, 32); err != nil {
		return
	}
	mode = os.FileMode(tmp)

	if tmp, err = strconv.ParseUint(conf["owner"], 10, 32); err != nil {
		return
	}
	uid = int(tmp)

	if tmp, err = strconv.ParseUint(conf["group"], 10, 32); err != nil {
		return
	}
	gid = int(tmp)

	return
}

type track struct {
	relativePath string
	encoder string
	needsReencode bool
}

func generateRegexp(ip, path string) (err error) {
	reg := fmt.Sprintf(`^(?P<prefix>[/\\]+%s[/\\]%s)[/\\]`, ip, path)
	reg += `(?P<relative>.+\.(?P<ext>[^\s\r\.\\\/]+))\s*$`
	filePath, err = regexp.Compile(reg)
	return
}

func main() {
	var (
		err error
		conf map[string]string
		guys []string
		files []track
	)

	debugger.Verbose = true
	defer func() {
		os.Exit(debugger.DumpErrorStack(err))
	}()

	if len(os.Args) < 2 {
		err = fmt.Errorf("Path to playlist file must be the first argument")
		return
	}

	if conf, err = parsejson.MapOfStrings(".config"); err != nil {
		return
	}

	if err = getSrcStat(conf); err != nil {
		return
	}

	if err = generateRegexp(conf["net-ip"], conf["net-path"]); err != nil {
		return
	}

	if guys, err = loadPlaylist(os.Args[1]); err != nil {
		return
	}

	if files, err = checkEncoders(guys); err != nil {
		return
	}

	for _, v := range files {
		if err = decideFile(v, conf["local-path"], conf["output-root"]); err != nil {
			return
		}
	}
}

func decideFile(guy track, src, destRoot string) (err error) {
	var (
		termWidth int
		srcFile, destDir, outFile, tempFile, destFile string
		stat os.FileInfo
	)
	srcFile = src + "/" + guy.relativePath

	if stat, err = os.Stat(srcFile); err != nil {
		return
	}
	destFile = stat.Name()
	destDir = destRoot + "/" + strings.TrimSuffix(guy.relativePath, destFile)
	fmt.Print("\033[2K\r")

	if err = os.MkdirAll(destDir, mode); err != nil {
		return
	}

	if guy.needsReencode {
		outFile = strings.TrimSuffix(stat.Name(), guy.encoder) + "m4a"
		destFile = destDir + "/" + outFile
	} else {
		destFile = destDir + "/" + destFile
	}

	if stat, err = os.Stat(destFile); err == nil {
		if stat.Size() > 0 {
			return
		} else {
			os.Remove(destFile)
		}
	}

	if termWidth, _, err = term.GetSize(int(os.Stdout.Fd())); err == nil {
		msg := destFile
		if len(destFile) >= termWidth -5 {
			msg = destFile[:termWidth -5]
		}
		fmt.Print(msg)
	}
	if guy.needsReencode {
		if tempDir == "" {
			if tempDir, err = os.MkdirTemp(destRoot, ".reencode_"); err != nil {
				return
			}
		}
		tempFile = tempDir + "/" + outFile
		args := buildCmd(srcFile, tempFile)
		command := exec.Command("ffmpeg", args...)
		var stdout, stderr []byte

		if stdout, stderr, err = cmd.RunCmd(command); err != nil {
			err = fmt.Errorf("failed. %s %s %w", string(stdout), string(stderr), err)
			return
		}
		if err = os.Rename(tempFile, destFile); err != nil {
			return
		}
	} else {
		err = os.Link(srcFile, destFile)
		if err != nil {
			err = fmt.Errorf("failed to link '%s' to '%s': %w", srcFile, destFile, err)
		}
	}

	return
}

//ffmpeg -i /mnt/media/Music/Young\ The\ Giant/Mind\ Over\ Matter/11\ -\ Teachers.flac  -c:a aac -vbr 5 -map_metadata 0 hork.m4a
func buildCmd(src, dest string) ([]string) {
	args := []string{"-i", src}
	args = append(args, stdArgs...)
	args = append(args, dest)

	return args
}

func checkEncoders(files []string) (tracklist []track, err error) {
	for _, v := range files {
		var tmp track
		if bytes.HasPrefix([]byte(v), BOM) {
			continue
		}
		tmp = scanTrack(v)
		if tmp.relativePath != "" {
			tracklist = append(tracklist, tmp)
		}
	}

	return
}

func scanTrack(path string) (guy track) {
	guy.relativePath = capturegroups.CaptureNamedGroup(filePath, path, "relative")
	guy.encoder = capturegroups.CaptureNamedGroup(filePath, path, "ext")

	switch strings.ToUpper(guy.encoder) {
		case "FLAC", "ALAC", "WAV", "APE", "AIFF":
			guy.needsReencode = true
		case "", "JPG", "PNG", "GIF", "TXT":
			return
	}
	return
}

func loadPlaylist(path string) (paths []string, err error) {
	var (
		data []byte
		s string
	)

	if data, err = os.ReadFile(path); err != nil {
		return
	}
	debug("loaded data, %d bytes",len(data))

	s = strings.ReplaceAll(string(data), `\r`, `\n`)
	s = strings.ReplaceAll(s, `\`, "/")

	debug("replaced \\ with /")

	paths = strings.Split(s, "\n")
	debug("split on newline: %d", len(paths))
	return
}

func debug(msg string, args ...any) {
	debugger.Debug(msg, args...)
}

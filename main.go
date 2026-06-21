package main
import (
	"bytes"
	"fmt"
	"regexp"
	"os"
	"github.com/ddelellis-pkg/debugger"
	"github.com/ddelellis-pkg/parsejson"
	"strings"
)

var (
	BOM = []byte{239, 187, 191}
	ext = regexp.MustCompile(`\.(?P<ext>[^s\.\\]+)$`)
)

func main() {
	var (
		err error
		conf map[string]string
		files, guys []string
	)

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

	if guys, err = loadPlaylist(os.Args[1], conf["net-ip"], conf["local-path"]); err != nil {
		return
	}

	files, err = checkEncoders(guys)
	fmt.Println(files)
}

func checkEncoders(files []string) (reencode []string, err error) {
	for _, v := range files {
		v = strings.TrimSpace(v)
		if bytes.HasPrefix([]byte(v), BOM) {
			continue
		}
		if ext.MatchString(v) && ext.FindStringSubmatch(strings.TrimSpace(v))[1] == "flac" {
			reencode = append(reencode, v)
		}
	}

	return
}

func loadPlaylist(path, ip, local string) (paths []string, err error) {
	var (
		data []byte
		s string
	)

	if data, err = os.ReadFile(path); err != nil {
		return
	}
	debug("loaded data, %d bytes",len(data))

	s = strings.ReplaceAll(string(data), ip, local)
	debug("replaced winders with local")

	s = strings.ReplaceAll(s, `\`, "/")
	debug("replaced \\ with /")

	s = strings.ReplaceAll(s, `\r`, `\n`)

	paths = strings.Split(s, "\n")
	debug("split on newline")
	return
}

func debug(msg string, args ...any) {
	debugger.Debug(msg, args...)
}

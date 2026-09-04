package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type cmdBuildOutput struct {
	DrvPath string            `json:"drvPath"`
	Outputs map[string]string `json:"outputs"`
}

func (out cmdBuildOutput) dto() nix.BuildResult {
	outputs := make(map[string]nix.StorePath, len(out.Outputs))
	for name, path := range out.Outputs {
		outputs[name] = nix.StorePath(path)
	}

	return nix.BuildResult{
		Derivation: nix.StorePath(out.DrvPath),
		Outputs:    outputs,
	}
}

type cmdPathInfoOutput struct {
	Ca               string   `json:"ca"`
	NarHash          string   `json:"narHash"`
	NarSize          int      `json:"narSize"`
	Path             string   `json:"path"`
	References       []string `json:"references"`
	RegistrationTime int      `json:"registrationTime"`
	Valid            bool     `json:"valid"`
}

// storeTargetToArg builds the store URL passed to nix for a StoreTarget. When URL is set it is
// used verbatim; otherwise an ssh-ng:// (or ssh://) URL is assembled from the SSH fields. The
// value is passed to nix as a single argv element, so no shell quoting is needed.
func storeTargetToArg(target *nix.StoreTarget) string {
	if target.URL != "" {
		return target.URL
	}

	protocol := "ssh-ng://"
	if target.UseLegacyProtocol {
		protocol = "ssh://"
	}

	var user string
	if target.User != "" {
		user = target.User + "@"
	}

	var params []string
	if target.KeyPath != "" {
		params = append(params, "ssh-key="+target.KeyPath)
	}

	if target.RemoteProgram != "" {
		params = append(params, "remote-program="+target.RemoteProgram)
	}

	if target.MaxConnections != 0 {
		params = append(params, "max-connections="+strconv.FormatInt(target.MaxConnections, 10))
	}

	if target.Compress != nil {
		params = append(params, fmt.Sprintf("compress=%t", *target.Compress))
	}

	if target.Trusted != nil {
		params = append(params, fmt.Sprintf("trusted=%t", *target.Trusted))
	}

	var query string
	if len(params) > 0 {
		query = "?" + strings.Join(params, "&")
	}

	return fmt.Sprintf("%s%s%s%s", protocol, user, target.Hostname, query)
}

// installableToArgs expands installables into nix CLI arguments. --file and --expr installables
// cannot be combined with other installables. Values are passed as distinct argv elements.
func installableToArgs(installables ...nix.Installable) ([]string, error) {
	args := make([]string, 0, len(installables)+2)

	for _, installable := range installables {
		if installable.Type() == nix.InstallableTypeFile && len(installables) != 1 {
			return nil, errors.New("--file installables cannot be provided multiple times")
		}

		if installable.Type() == nix.InstallableTypeExpression && len(installables) != 1 {
			return nil, errors.New("--expr installables cannot be provided multiple times")
		}

		switch t := installable.Type(); t {
		case nix.InstallableTypeFlakeOutput, nix.InstallableTypeStorePath:
		case nix.InstallableTypeFile:
			args = append(args, "--file")
		case nix.InstallableTypeExpression:
			args = append(args, "--expr")
		default:
			return nil, fmt.Errorf("unhandled installable type %+v", t)
		}

		args = append(args, installable.String())
	}

	return args, nil
}

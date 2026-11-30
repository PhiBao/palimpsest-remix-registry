package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
)

type rpcRequest struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      int       `json:"id"`
	Method  string    `json:"method"`
	Params  rpcParams `json:"params"`
}

type rpcParams struct {
	Path   string `json:"path"`
	Data   string `json:"data"`
	Height string `json:"height"`
	Prove  bool   `json:"prove"`
}

type rpcResponse struct {
	Result struct {
		Response struct {
			ResponseBase struct {
				Error *json.RawMessage `json:"Error"`
				Data  string           `json:"Data"`
				Log   string           `json:"Log"`
			} `json:"ResponseBase"`
		} `json:"response"`
	} `json:"result"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// QueryRPC performs a read-only abci_query against a Gno node. The returned
// string is the raw ResponseBase.Data decoded from base64.
func QueryRPC(rpc, path, data string) (string, error) {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0", ID: 1, Method: "abci_query",
		Params: rpcParams{
			Path:   path,
			Data:   base64.StdEncoding.EncodeToString([]byte(data)),
			Height: "0", Prove: false,
		},
	})
	if err != nil {
		return "", err
	}
	resp, err := http.Post(rpc, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("rpc unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var parsed rpcResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("bad rpc response: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("rpc error: %s", parsed.Error.Message)
	}
	base := parsed.Result.Response.ResponseBase
	if base.Error != nil {
		return "", fmt.Errorf("query failed: %s", base.Log)
	}
	decoded, err := base64.StdEncoding.DecodeString(base.Data)
	if err != nil {
		return "", fmt.Errorf("bad rpc data: %w", err)
	}
	return string(decoded), nil
}

// RPCStatus reads the node's chain id and latest height.
func RPCStatus(rpc string) (chainID, height string, err error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "status", "params": map[string]any{},
	})
	if err != nil {
		return "", "", err
	}
	resp, err := http.Post(rpc, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	var parsed struct {
		Result struct {
			NodeInfo struct {
				Network string `json:"network"`
			} `json:"node_info"`
			SyncInfo struct {
				Height string `json:"latest_block_height"`
			} `json:"sync_info"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", "", err
	}
	return parsed.Result.NodeInfo.Network, parsed.Result.SyncInfo.Height, nil
}

// QFile fetches one source file (or a file listing when name is empty).
func QFile(rpc, pkgPath, name string) (string, error) {
	target := pkgPath
	if name != "" {
		target += "/" + name
	}
	return QueryRPC(rpc, "vm/qfile", target)
}

// QRender fetches a realm's rendered page for a render path.
func QRender(rpc, pkgPath, renderPath string) (string, error) {
	return QueryRPC(rpc, "vm/qrender", pkgPath+":"+renderPath)
}

// GnokeyCall signs and broadcasts a realm call. Keys never leave gnokey.
func GnokeyCall(rpc, chainID, key, pass, pkgPath, fn string, args []string, sendUgnot int64) (string, error) {
	cmdArgs := []string{
		"maketx", "call", "-insecure-password-stdin", "-quiet",
		"-remote", rpc, "-chainid", chainID,
		"-pkgpath", pkgPath, "-func", fn,
		"-gas-fee", "30000ugnot", "-gas-wanted", "20000000",
	}
	for _, arg := range args {
		cmdArgs = append(cmdArgs, "-args", arg)
	}
	if sendUgnot > 0 {
		cmdArgs = append(cmdArgs, "-send", fmt.Sprintf("%dugnot", sendUgnot))
	}
	cmdArgs = append(cmdArgs, key)
	// gnokey prompts for the key's passphrase on the terminal. The CLI does
	// not read, store, or forward any secret itself.
	cmd := exec.Command("gnokey", cmdArgs...)
	cmd.Stdin = strings.NewReader(pass + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("gnokey call failed: %w\n%s", err, string(out))
	}
	return string(out), nil
}

// GnokeyAddPkg uploads a package directory. Keys never leave gnokey.
func GnokeyAddPkg(rpc, chainID, key, pass, pkgPath, pkgDir string) (string, error) {
	cmdArgs := []string{
		"maketx", "addpkg", "-insecure-password-stdin", "-quiet",
		"-remote", rpc, "-chainid", chainID,
		"-pkgpath", pkgPath, "-pkgdir", pkgDir,
		"-gas-fee", "60000ugnot", "-gas-wanted", "50000000",
		"-max-deposit", "20000000ugnot", key,
	}
	cmd := exec.Command("gnokey", cmdArgs...)
	cmd.Stdin = strings.NewReader(pass + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("gnokey addpkg failed: %w\n%s", err, string(out))
	}
	return string(out), nil
}

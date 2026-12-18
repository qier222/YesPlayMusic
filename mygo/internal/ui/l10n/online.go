package l10n

import (
	"errors"
	"strings"
	"syscall"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/plugin"
)

// wsaAddrInUse is what Windows says for EADDRINUSE.
const wsaAddrInUse = syscall.Errno(10048)

// Why is what a source or the app says went wrong with a source, or fallback
// when neither says anything.
func Why(err error, fallback string) string {
	var gone *model.SourceMissing
	if errors.As(err, &gone) {
		return SourceErrNotFound(gone.ID)
	}
	var e *model.SourceError
	if errors.As(err, &e) && (e.Reason != "" || e.Cause != nil) {
		return Explain(e)
	}
	return fallback
}

// ErrorText says what went wrong with a source on a page.
func ErrorText(err error) string {
	var gone *model.SourceMissing
	if errors.As(err, &gone) {
		return RemotePluginMissing(gone.ID)
	}
	var se *model.SourceError
	if errors.As(err, &se) && se.Reason == "" && se.Cause == nil {
		if se.Kind == model.SourceSignIn {
			return RemoteNeedSignIn()
		}
		return RemoteErrorKind(kindName(se.Kind))
	}
	return Explain(err)
}

func kindName(k model.SourceErrorKind) string {
	return [...]string{"failed", "signIn", "setup", "unavailable", "unsupported", "stopped"}[k]
}

// Explain words an error of a source, of a plugin or of installing one.
func Explain(err error) string {
	var gone *model.SourceMissing
	var se *model.SourceError
	var pe *plugin.Error
	var fault *plugin.Fault
	var bad *plugin.ManifestError
	var ie *plugin.InstallError
	switch {
	case errors.As(err, &gone):
		return SourceErrNotFound(gone.ID)
	case errors.As(err, &se):
		switch {
		case se.Reason != "":
			return se.Reason
		case se.Cause == nil:
			return kindName(se.Kind)
		case errors.As(se.Cause, &bad):
			return se.Source + "：" + manifestError(bad)
		}
		return Explain(se.Cause)
	case errors.As(err, &fault):
		return pluginFault(fault)
	case errors.As(err, &pe):
		return pluginError(pe)
	case errors.As(err, &ie):
		return installError(ie)
	case errors.As(err, &bad):
		return manifestError(bad)
	case errors.Is(err, syscall.EADDRINUSE), errors.Is(err, wsaAddrInUse):
		return PortInUse()
	}
	return err.Error()
}

func pluginFault(e *plugin.Fault) string {
	switch e.Kind {
	case plugin.NoManifestFile:
		return PluginErrNoManifestDir(e.Value)
	case plugin.AppTooOld:
		return PluginErrMinVersionSimple(e.Plugin, e.Value)
	case plugin.DuplicateID:
		return PluginErrDuplicateId(e.Value)
	case plugin.Stopped:
		return PluginErrStopped(e.Plugin)
	case plugin.NoSuchOp:
		return SourceErrUnsupported(e.Plugin, e.Value)
	case plugin.NoObject:
		return PluginErrNotObject(e.Plugin, e.Value)
	case plugin.NoArray:
		return PluginErrNotArray(e.Plugin, e.Value)
	case plugin.BadStream:
		return PluginErrInvalidStreamUrl(e.Plugin)
	}
	return e.Error()
}

func pluginError(e *plugin.Error) string {
	switch e.Reason {
	case plugin.LoadTimeout:
		return PluginErrLoadTimeout()
	case plugin.OpTimeout:
		return PluginErrOpTimeout(e.Op, int(e.Limit.Seconds()))
	case plugin.Closed:
		return PluginErrClosed()
	case plugin.Runaway:
		return PluginErrTimeoutDisabled(int(e.Limit.Seconds()))
	case plugin.OutOfMemory:
		return PluginErrOomDisabled()
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Error()
}

func installError(ie *plugin.InstallError) string {
	switch ie.Kind {
	case plugin.InstallEmptyLink:
		return PluginErrEmptyLink()
	case plugin.InstallInvalidLink:
		return PluginErrInvalidLink()
	case plugin.InstallNotFound:
		return PluginErrNotFoundUrl(ie.Detail)
	case plugin.InstallTooLarge:
		return PluginErrTooLarge()
	case plugin.InstallInvalidZip:
		return PluginErrInvalidZip()
	case plugin.InstallNoManifest:
		return PluginErrNoManifestInLink()
	case plugin.InstallNoManifestInPath:
		return PluginErrNoManifestInPath(ie.Detail)
	case plugin.InstallMissingEntry:
		return PluginErrMissingEntry(ie.Detail)
	case plugin.InstallRepoNotFound:
		return PluginErrRepoNotFound(ie.Detail)
	case plugin.InstallRateLimited:
		return PluginErrGithubRateLimit()
	case plugin.InstallHTTP:
		return PluginErrDownloadHttp(ie.Status)
	case plugin.InstallNetwork:
		return PluginErrDownloadNetwork(ie.Detail)
	case plugin.InstallSyncLinked:
		return PluginErrSyncSymlink()
	case plugin.InstallSyncOverlap:
		return PluginErrSyncOverlap()
	case plugin.InstallBadManifest:
		return manifestError(ie.Manifest)
	}
	if ie.Detail != "" {
		return ie.Detail
	}
	return ie.Error()
}

func manifestError(e *plugin.ManifestError) string {
	switch e.Kind {
	case plugin.BadJSON:
		return PluginErrManifestJson(e.Value)
	case plugin.NotObject:
		return PluginErrManifestObject()
	case plugin.BadID:
		return PluginErrManifestIdChars(e.Value)
	case plugin.LocalID:
		return PluginErrManifestIdLocal()
	case plugin.NoName:
		return PluginErrManifestNoName()
	case plugin.BadMain:
		return PluginErrManifestMain(e.Value)
	case plugin.BadIcon:
		return PluginErrManifestIcon(e.Value)
	case plugin.BadPlayer:
		return PluginErrManifestPlayer(e.Value)
	}
	return e.Error()
}

// List joins names as the language does.
func List(names []string) string {
	if c := BCP47(); strings.HasPrefix(c, "zh") || strings.HasPrefix(c, "ja") {
		return strings.Join(names, "、")
	}
	return strings.Join(names, ", ")
}

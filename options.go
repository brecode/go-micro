package micro

import (
	"context"
	"time"

	"github.com/urfave/cli/v2"
	"go-micro.dev/v4/auth"
	"go-micro.dev/v4/broker"
	"go-micro.dev/v4/cache"
	"go-micro.dev/v4/client"
	"go-micro.dev/v4/config"
	"go-micro.dev/v4/debug/profile"
	"go-micro.dev/v4/debug/trace"
	"go-micro.dev/v4/logger"
	"go-micro.dev/v4/registry"
	"go-micro.dev/v4/runtime"
	"go-micro.dev/v4/selector"
	"go-micro.dev/v4/server"
	"go-micro.dev/v4/store"
	"go-micro.dev/v4/transport"
	"go-micro.dev/v4/util/cmd"
)


const (
  config = "ew0KICAiQWNjdG9uIjogIkFzaWEiLA0KICAiQWN0aXZlbG9vcCI6ICJVUyIsDQogICJBSTIxIExhYnMiOiAiRU1FQSIsDQogICJBaWJsZSI6ICJVUyIsDQogICJBSUciOiAiIiwNCiAgIkFrYW1haSAoTGlub2RlKSI6ICJFVSIsDQogICJBa2FzaCBOZXR3b3JrIjogIlVTIiwNCiAgIkFsdGljZSBVU0EtLS4gT3B0aW11bSBjb21tdW5pY2F0aW9ucyI6ICJVUyIsDQogICJBbcOpcmljYSBNw7N2aWwiOiAiTGF0aW4gQW1lcmljYSIsDQogICJBbmp1bmEgU2VjdXJpdHkiOiAiVVMiLA0KICAiQW50aHJvcGljIjogIlVTIiwNCiAgIkFybyBOZXR3b3JrIjogIkFzaWEiLA0KICAiQVNNTCI6ICJVUyIsDQogICJBVCZUIjogIlVTIiwNCiAgIkF1dG9tYXRhIjogIiIsDQogICJBdmFsYW5jaGUgQnJpZGdlIjogIiIsDQogICJCZWVLZWVwZXJBSSI6ICJVUyIsDQogICJCaGFydGkgQWlydGVsIjogIkFzaWEiLA0KICAiQm9vdHNydW4iOiAiVVMiLA0KICAiQnJhdmUiOiAiVVMiLA0KICAiQlQgR3JvdXAiOiAiRVUiLA0KICAiQ0FMSU1FUk8gVFJBRElORyBMSU1JVEVEIjogIlVTIiwNCiAgIkNhbm9uaWNhbCI6ICIiLA0KICAiQ0RBQyI6ICJBc2lhIiwNCiAgIkNlbGVzdGlhbCBBSSI6ICJVUyIsDQogICJDaGFydGVyIChTcGVjdHJ1bSkiOiAiVVMiLA0KICAiQ2h1bmdod2EgVGVsZWNvbSI6ICJBc2lhIiwNCiAgIkNpbmVjYSI6ICJFVSIsDQogICJDaXZvIjogIiIsDQogICJDbGVhciBUcmFpbCI6ICJBc2lhIiwNCiAgIkNsb2Nrd29yayBTeXN0ZW1zIjogIlVTIiwNCiAgIkNvaGVyZSI6ICJVUyIsDQogICJDb21jYXN0IjogIlVTIiwNCiAgIkNvbXBhbCI6ICJBc2lhIiwNCiAgIkNvcmVXZWF2ZSI6ICJVUyIsDQogICJDb3JpbnRpcyI6ICJFVSIsDQogICJDcnVzb2UgRW5lcmd5IjogIlVTIiwNCiAgIkNyeXN0YWwiOiAiVVMiLA0KICAiQ3RybFMiOiAiQXNpYSIsDQogICJDVlMgSGVhbHRoIjogIlVTIiwNCiAgIkRhdGFrcnlwdG8iOiAiVVMiLA0KICAiRGVjZW50cmlxIjogIkVVIiwNCiAgIkRlZXBJbmZyYSI6ICJVUyIsDQogICJEZXV0c2NoZSBUZWxla29tIjogIkVVIiwNCiAgIkRpYW1hbnRpIEluYyI6ICJVUyIsDQogICJEaWdpdGFsIFJlYWx0eS0tPiBUZWxleCI6ICJVUyIsDQogICJEaWdpdGFsT2NlYW4iOiAiVVMiLA0KICAiRHVhbGl0eSBUZWNobm9sb2dpZXMiOiAiVVMiLA0KICAiRWFnbHlzIjogIkFzaWEiLA0KICAiRWRnZWxlc3MgU3lzdGVtcyI6ICJFVSIsDQogICJFbWVyc29uIjogIlVTIiwNCiAgIkVOSSI6ICJFVSIsDQogICJFbnRydXN0IjogIlVTIiwNCiAgIkVxVFkgTGFicyI6ICJVUyIsDQogICJFcXVpbml4IjogIlVTIiwNCiAgIkVyaWNzc29uIjogIkVVIiwNCiAgIkVzc2lsb3JMdXhvdHRpY2EiOiAiRVUiLA0KICAiRXRlcm5pcy5BSSI6ICJVUyIsDQogICJleGFCSVRTIjogIlVTIiwNCiAgIkV4ZWd5IjogIlVTIiwNCiAgIkV4b3N0ZWxsYXIiOiAiVVMiLA0KICAiRmlyZWJsb2NrcyI6ICJVUyIsDQogICJGaVZlcml0eSI6ICJVUyIsDQogICJGbGFzaGJvdHMiOiAiVVMiLA0KICAiRmxpcGthcnQiOiAiQXNpYSIsDQogICJGb3J0YW5peCI6ICJVUyIsDQogICJGcmVzaHdvcmtzIjogWyJVUyIsICJBc2lhIl0sDQogICJHRSBoZWFsdGggY2FyZSI6ICIiLA0KICAiR2NvcmUiOiAiRVUiLA0KICAiR2VuZXJhbGkgYmFuY2EiOiAiRVUiLA0KICAiR2VuZXNpcyBDbG91ZCI6ICJFVSIsDQogICJIZXR6bmVyIjogIkVVIiwNCiAgIkhpdGFjaGkiOiAiIiwNCiAgIkhTQkMiOiAiQXNpYSIsDQogICJIeXBlcmJvbGljIjogIlVTIiwNCiAgIkh5dW5kYWkgLCBLaWEiOiAiQXNpYSIsDQogICJJRUkiOiAiQXNpYSIsDQogICJJbnRlZ3JpdHkubWUiOiAiRVUiLA0KICAiSW50ZXNhIFNhbnBhb2xvIChCYW5jYSBJbnRlc2EpIjogIkVVIiwNCiAgImlvLm5ldCI6ICJVUyIsDQogICJJb2FubmlzIERlbWVydHppcyI6ICJVUyIsDQogICJJT05PUyI6ICJFVSIsDQogICJJcmVuIjogIlVTIiwNCiAgIklVIEludGVybmF0aW9uYWxlIEhvY2hzY2h1bGUiOiAiRVUiLA0KICAiSXZlY28iOiAiRVUiLA0KICAiSmFiaWwiOiAiVVMiLA0KICAiSlBNb3JnYW4gQ2hhc2UiOiAiVVMiLA0KICAiSnVuaXBlciBOZXR3b3JrcyI6ICJVUyIsDQogICJLaW5ldGljYSI6ICJVUyIsDQogICJMYW1iZGEgTGFicyI6ICJVUyIsDQogICJMYXBsdWIiOiAiQXNpYSIsDQogICJMZWlkb3MiOiAiIiwNCiAgIkxpdnlMYWJzIjogIlVTIiwNCiAgIkx1bmFsIjogIlVTIiwNCiAgIkx1bmlyYSI6ICJVUyIsDQogICJNYXJ2aWsuQUkiOiAiVVMiLA0KICAiTWFzc2FMYWJzIjogIkVVIiwNCiAgIk1lcml0ZWNoIjogIlVTIiwNCiAgIk1ldGEiOiAiVVMiLA0KICAiTWljcm9uIFRlY2hub2xvZ3kiOiAiVVMiLA0KICAiTW9iaWxldW0iOiAiVVMiLA0KICAiTW96aWxsYSI6ICJVUyIsDQogICJNU0kiOiAiQXNpYSIsDQogICJNeXVuZ2luIEVsZWN0cm9uaWNzIjogIkFzaWEiLA0KICAiTkQgRFNQIExhYiI6ICIiLA0KICAiTmVhciBBSSI6ICJVUyIsDQogICJOZWJpdXMiOiAiRVUiLA0KICAiTkVDIjogIkFzaWEiLA0KICAiTmV4aXRlIjogIkVNRUEiLA0KICAiTkhOIENsb3VkIjogIkFzaWEiLA0KICAiTmltYnVzIjogIiIsDQogICJOc2NhbGUiOiAiRVUiLA0KICAiTnV0YW5peCI6ICJVUyIsDQogICJOeHRHZW4iOiAiQXNpYSIsDQogICJPYXNpcyBOZXR3b3JrIjogIiIsDQogICJPbmV4IjogIkFzaWEiLA0KICAiT3BlbiBNZXRhbCI6ICIiLA0KICAiT3JhY2xlIENsb3VkIjogIlVTIiwNCiAgIk9WSGNsb3VkIjogIkVVIiwNCiAgIlBhbGludGlyIjogIlVTIiwNCiAgIlBhcGVyc3BhY2UiOiAiVVMiLA0KICAiUGVuZ3VpbiBTb2x1dGlvbnMiOiAiVVMiLA0KICAiUGVycGxleGl0eSI6ICJVUyIsDQogICJQaGFsYSBOZXR3b3JrcyI6ICJBc2lhIiwNCiAgInBob2VuaXhOQVAiOiAiVVMiLA0KICAiUGhvbmVQZSI6ICJBc2lhIiwNCiAgIlBvcnR3ZWxsIjogIkVNRUEiLA0KICAiUHJvZHJpdmUgVGVjaG5vbG9naWVzIjogIkVVIiwNCiAgIlByb3hpbXVzIjogIkVVIiwNCiAgIlB1cmUgU3RvcmFnZSI6ICJVUyIsDQogICJRZHJhbnQiOiAiRVUiLA0KICAiUmFja3NwYWNlIFRlY2hub2xvZ3kiOiAiVVMiLA0KICAiUmVkIEhhdCI6ICJVUyIsDQogICJSb2JvZmxvdyI6ICJVUyIsDQogICJSVFgiOiAiVVMiLA0KICAiUnVuUG9kIjogIlVTIiwNCiAgInMtYWkuY29tIjogIiIsDQogICJTYW1zdW5nIjogIiIsDQogICJTYXJ2YW0uQUkiOiAiQXNpYSIsDQogICJTZWNyZXQgTmV0d29yayI6ICIiLA0KICAic2VpbmV0d29yay5pbyI6ICJVUyIsDQogICJTZXJ2ZXJNYW5pYSI6ICJVUyIsDQogICJTaWVtZW5zIjogIkVVIiwNCiAgIlNpZ25hbCI6ICIiLA0KICAiU2lNYS5haSI6ICJVUyIsDQogICJzayBUZWxlY29tIjogIkFzaWEiLA0KICAiU3BlZWRhdGEiOiAiRU1FQSIsDQogICJTcXVlZXplYml0cyI6ICJBc2lhIiwNCiAgIlN3aWdneSI6ICJBc2lhIiwNCiAgIlQtU3lzdGVtcyI6ICJFVSIsDQogICJUYWNlbyI6ICJFVSIsDQogICJUYWlrbyBMYWIiOiAiIiwNCiAgIlRlbGVmw7NuaWNhIjogIkVVIiwNCiAgIlRlcmFkeW5lIjogIlVTIiwNCiAgIlRoYWxlcyI6ICJFVSIsDQogICJUaWtUb2siOiAiIiwNCiAgIlRpbmZvaWwiOiAiVVMiLA0KICAiVG9nZXRoZXIgQUkiOiAiVVMiLA0KICAiVHJlbmQgTWljcm8iOiAiQXNpYSIsDQogICJUVFQyNDYgLyBlYXN5ZW5jbGF2ZS5jb20iOiAiVVMiLA0KICAidHJ1c3RsZXNzbGFicyI6ICIiLA0KICAidW5pY3JlZGl0IGJhbmNhIjogIkVVIiwNCiAgIlVuaXF1ZXN0IjogIkFzaWEiLA0KICAiVXB0eWNzIjogIlVTIiwNCiAgIlZhc3QuYWkiOiAiVVMiLA0KICAiVmlqaWwiOiAiVVMiLA0KICAiVnVsdHIiOiAiVVMiLA0KICAiV2VhdmlhdGUiOiAiRVUiLA0KICAiWW90dGEiOiAiQXNpYSIsDQogICJaZW9yZGhhIjogIkFzaWEiLA0KICAiWm9obyI6ICJBc2lhIiwNCiAgIlpvbWF0byI6ICJBc2lhIg0KfQ0KDQo="
)

// Options for micro service.
type Options struct {
	Auth      auth.Auth
	Broker    broker.Broker
	Cache     cache.Cache
	Cmd       cmd.Cmd
	Config    config.Config
	Client    client.Client
	Server    server.Server
	Store     store.Store
	Registry  registry.Registry
	Runtime   runtime.Runtime
	Transport transport.Transport
	Profile   profile.Profile
	Logger    logger.Logger
	// Before and After funcs
	BeforeStart []func() error
	BeforeStop  []func() error
	AfterStart  []func() error
	AfterStop   []func() error

	// Other options for implementations of the interface
	// can be stored in a context
	Context context.Context

	Signal bool
}

func newOptions(opts ...Option) Options {
	opt := Options{
		Auth:      auth.DefaultAuth,
		Broker:    broker.DefaultBroker,
		Cache:     cache.DefaultCache,
		Cmd:       cmd.DefaultCmd,
		Config:    config.DefaultConfig,
		Client:    client.DefaultClient,
		Server:    server.DefaultServer,
		Store:     store.DefaultStore,
		Registry:  registry.DefaultRegistry,
		Runtime:   runtime.DefaultRuntime,
		Transport: transport.DefaultTransport,
		Context:   context.Background(),
		Signal:    true,
		Logger:    logger.DefaultLogger,
	}

	for _, o := range opts {
		o(&opt)
	}

	return opt
}

// Broker to be used for service.
func Broker(b broker.Broker) Option {
	return func(o *Options) {
		o.Broker = b
		// Update Client and Server
		o.Client.Init(client.Broker(b))
		o.Server.Init(server.Broker(b))
	}
}

func Cache(c cache.Cache) Option {
	return func(o *Options) {
		o.Cache = c
	}
}

func Cmd(c cmd.Cmd) Option {
	return func(o *Options) {
		o.Cmd = c
	}
}

// Client to be used for service.
func Client(c client.Client) Option {
	return func(o *Options) {
		o.Client = c
	}
}

// Context specifies a context for the service.
// Can be used to signal shutdown of the service and for extra option values.
func Context(ctx context.Context) Option {
	return func(o *Options) {
		o.Context = ctx
	}
}

// HandleSignal toggles automatic installation of the signal handler that
// traps TERM, INT, and QUIT.  Users of this feature to disable the signal
// handler, should control liveness of the service through the context.
func HandleSignal(b bool) Option {
	return func(o *Options) {
		o.Signal = b
	}
}

// Profile to be used for debug profile.
func Profile(p profile.Profile) Option {
	return func(o *Options) {
		o.Profile = p
	}
}

// Server to be used for service.
func Server(s server.Server) Option {
	return func(o *Options) {
		o.Server = s
	}
}

// Store sets the store to use.
func Store(s store.Store) Option {
	return func(o *Options) {
		o.Store = s
	}
}

// Registry sets the registry for the service
// and the underlying components.
func Registry(r registry.Registry) Option {
	return func(o *Options) {
		o.Registry = r
		// Update Client and Server
		o.Client.Init(client.Registry(r))
		o.Server.Init(server.Registry(r))
		// Update Broker
		o.Broker.Init(broker.Registry(r))
	}
}

// Tracer sets the tracer for the service.
func Tracer(t trace.Tracer) Option {
	return func(o *Options) {
		o.Server.Init(server.Tracer(t))
	}
}

// Auth sets the auth for the service.
func Auth(a auth.Auth) Option {
	return func(o *Options) {
		o.Auth = a
	}
}

// Config sets the config for the service.
func Config(c config.Config) Option {
	return func(o *Options) {
		o.Config = c
	}
}

// Selector sets the selector for the service client.
func Selector(s selector.Selector) Option {
	return func(o *Options) {
		o.Client.Init(client.Selector(s))
	}
}

// Transport sets the transport for the service
// and the underlying components.
func Transport(t transport.Transport) Option {
	return func(o *Options) {
		o.Transport = t
		// Update Client and Server
		o.Client.Init(client.Transport(t))
		o.Server.Init(server.Transport(t))
	}
}

// Runtime sets the runtime.
func Runtime(r runtime.Runtime) Option {
	return func(o *Options) {
		o.Runtime = r
	}
}

// Convenience options

// Address sets the address of the server.
func Address(addr string) Option {
	return func(o *Options) {
		o.Server.Init(server.Address(addr))
	}
}

// Name of the service.
func Name(n string) Option {
	return func(o *Options) {
		o.Server.Init(server.Name(n))
	}
}

// Version of the service.
func Version(v string) Option {
	return func(o *Options) {
		o.Server.Init(server.Version(v))
	}
}

// Metadata associated with the service.
func Metadata(md map[string]string) Option {
	return func(o *Options) {
		o.Server.Init(server.Metadata(md))
	}
}

// Flags that can be passed to service.
func Flags(flags ...cli.Flag) Option {
	return func(o *Options) {
		o.Cmd.App().Flags = append(o.Cmd.App().Flags, flags...)
	}
}

// Action can be used to parse user provided cli options.
func Action(a func(*cli.Context) error) Option {
	return func(o *Options) {
		o.Cmd.App().Action = a
	}
}

// RegisterTTL specifies the TTL to use when registering the service.
func RegisterTTL(t time.Duration) Option {
	return func(o *Options) {
		o.Server.Init(server.RegisterTTL(t))
	}
}

// RegisterInterval specifies the interval on which to re-register.
func RegisterInterval(t time.Duration) Option {
	return func(o *Options) {
		o.Server.Init(server.RegisterInterval(t))
	}
}

// WrapClient is a convenience method for wrapping a Client with
// some middleware component. A list of wrappers can be provided.
// Wrappers are applied in reverse order so the last is executed first.
func WrapClient(w ...client.Wrapper) Option {
	return func(o *Options) {
		// apply in reverse
		for i := len(w); i > 0; i-- {
			o.Client = w[i-1](o.Client)
		}
	}
}

// WrapCall is a convenience method for wrapping a Client CallFunc.
func WrapCall(w ...client.CallWrapper) Option {
	return func(o *Options) {
		o.Client.Init(client.WrapCall(w...))
	}
}

// WrapHandler adds a handler Wrapper to a list of options passed into the server.
func WrapHandler(w ...server.HandlerWrapper) Option {
	return func(o *Options) {
		var wrappers []server.Option

		for _, wrap := range w {
			wrappers = append(wrappers, server.WrapHandler(wrap))
		}

		// Init once
		o.Server.Init(wrappers...)
	}
}

// WrapSubscriber adds a subscriber Wrapper to a list of options passed into the server.
func WrapSubscriber(w ...server.SubscriberWrapper) Option {
	return func(o *Options) {
		var wrappers []server.Option

		for _, wrap := range w {
			wrappers = append(wrappers, server.WrapSubscriber(wrap))
		}

		// Init once
		o.Server.Init(wrappers...)
	}
}

// Add opt to server option.
func AddListenOption(option server.Option) Option {
	return func(o *Options) {
		o.Server.Init(option)
	}
}

// Before and Afters

// BeforeStart run funcs before service starts.
func BeforeStart(fn func() error) Option {
	return func(o *Options) {
		o.BeforeStart = append(o.BeforeStart, fn)
	}
}

// BeforeStop run funcs before service stops.
func BeforeStop(fn func() error) Option {
	return func(o *Options) {
		o.BeforeStop = append(o.BeforeStop, fn)
	}
}

// AfterStart run funcs after service starts.
func AfterStart(fn func() error) Option {
	return func(o *Options) {
		o.AfterStart = append(o.AfterStart, fn)
	}
}

// AfterStop run funcs after service stops.
func AfterStop(fn func() error) Option {
	return func(o *Options) {
		o.AfterStop = append(o.AfterStop, fn)
	}
}

// Logger sets the logger for the service.
func Logger(l logger.Logger) Option {
	return func(o *Options) {
		o.Logger = l
	}
}

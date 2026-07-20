package zap

type Logger struct {
	callerSkip      int
}

type Option interface {
	apply(*Logger)
}

type optionFunc func(*Logger)

func (f optionFunc) apply(log *Logger) { f(log) }

func New() *Logger {
	return &Logger{}
}

func (l *Logger) WithOptions(opts ...Option) *Logger {
	c := &Logger{}
	c.callerSkip = l.callerSkip
	for _, opt := range opts {
		opt.apply(c)
	}
	return c
}

func AddCallerSkip(delta int) Option {
	return optionFunc(func(log *Logger) {
		log.callerSkip += delta
	})
}

func (l *Logger) CallerSkip() int {
	return l.callerSkip
}

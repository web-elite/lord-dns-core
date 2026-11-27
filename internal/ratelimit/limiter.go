package ratelimit
import("sync";"time")
type bucket struct{tokens float64;last,seen time.Time}
type Limiter struct{mu sync.Mutex;buckets map[string]*bucket;rate,burst float64;max int}
func New(rate,burst float64,max int)*Limiter{
	if rate<=0{rate=25};if burst<1{burst=rate*2};if max<128{max=4096}
	return &Limiter{buckets:make(map[string]*bucket),rate:rate,burst:burst,max:max}
}
func(l *Limiter)Allow(key string)bool{
	now:=time.Now();l.mu.Lock();defer l.mu.Unlock()
	b:=l.buckets[key]
	if b==nil{if len(l.buckets)>=l.max{for k,v:=range l.buckets{if now.Sub(v.seen)>5*time.Minute{delete(l.buckets,k)}};if len(l.buckets)>=l.max{return false}}
		b=&bucket{tokens:l.burst,last:now,seen:now};l.buckets[key]=b}
	b.tokens+=now.Sub(b.last).Seconds()*l.rate;if b.tokens>l.burst{b.tokens=l.burst};b.last=now;b.seen=now
	if b.tokens<1{return false};b.tokens--;return true
}

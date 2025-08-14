package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	pb "github.com/haikuql/proto/generated"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
)

type meterServer struct {
	pb.UnimplementedMeterServer
	sc      *SyllableCounter
	reqCnt  prometheus.Counter
	reqDur  prometheus.Histogram
}

var (
	reqCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "syllable_requests_total",
		Help: "Total syllable counting requests",
	})
	reqDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name: "syllable_request_duration_seconds",
		Help: "Syllable counting request duration",
	})
)

func (s *meterServer) Count(ctx context.Context, req *pb.MeterReq) (*pb.MeterResp, error) {
	start := time.Now()
	defer func() {
		reqCounter.Inc()
		reqDuration.Observe(time.Since(start).Seconds())
	}()
	
	if len(req.Words) == 0 {
		return &pb.MeterResp{Syllables: []int32{}}, nil
	}
	
	counts := s.sc.BatchCount(req.Words)
	syllables := make([]int32, len(counts))
	for i, count := range counts {
		syllables[i] = int32(count)
	}
	
	return &pb.MeterResp{Syllables: syllables}, nil
}

func main() {
	// gRPC server
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	
	sc := NewSyllableCounter()
	s := grpc.NewServer()
	pb.RegisterMeterServer(s, &meterServer{sc: sc})
	
	// metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("metrics server listening on :9102")
		http.ListenAndServe(":9102", nil)
	}()
	
	log.Printf("syllable meter service listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
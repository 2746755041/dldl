package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"sync"

	"dldlserver/internal/gateway/codec"
	"dldlserver/internal/gateway/dispatch"
	"dldlserver/internal/gateway/router"
)

type Server struct {
	addr       string
	logger     *slog.Logger
	dispatcher *dispatch.Dispatcher
}

func New(addr string, logger *slog.Logger, dispatcher *dispatch.Dispatcher) *Server {
	return &Server{
		addr:       addr,
		logger:     logger,
		dispatcher: dispatcher,
	}
}

func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	s.logger.Info("gateway listening", "addr", s.addr)

	var wg sync.WaitGroup
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				break
			}
			s.logger.Error("accept failed", "err", err)
			continue
		}

		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			defer c.Close()
			s.serveConn(ctx, c)
		}(conn)
	}

	wg.Wait()
	return nil
}

func (s *Server) serveConn(ctx context.Context, conn net.Conn) {
	session := &router.Session{SessionID: conn.RemoteAddr().String()}
	s.logger.Info("client connected", "remote", conn.RemoteAddr().String())

	for {
		packet, err := codec.ReadPacket(conn)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				s.logger.Warn("read packet failed", "remote", conn.RemoteAddr().String(), "err", err)
			}
			return
		}

		result, err := s.dispatcher.Dispatch(ctx, session, packet)
		if err != nil {
			s.logger.Warn("dispatch failed", "mid", packet.Mid, "account", session.Account, "role_id", session.RoleID, "err", err)
			continue
		}

		s.logger.Info("packet dispatched",
			"mid", packet.Mid,
			"account", session.Account,
			"role_id", session.RoleID,
			"target_service", result.TargetService,
			"target_node", result.TargetNodeID,
			"response_packets", len(result.Packets),
			"response_mids", packetMIDs(result.Packets),
		)

		for _, outbound := range result.Packets {
			if err := codec.WritePacket(conn, outbound); err != nil {
				s.logger.Warn("write packet failed", "remote", conn.RemoteAddr().String(), "mid", outbound.Mid, "err", err)
				return
			}
		}
	}
}

func packetMIDs(packets []router.Packet) []int32 {
	mids := make([]int32, 0, len(packets))
	for _, packet := range packets {
		mids = append(mids, int32(packet.Mid))
	}
	return mids
}

package service

import "vibe-music-server/internal/pkg/result"

type Result[T any] = result.Result[T]

type Nil = result.Nil

type PageResult[T any] = result.PageResult[T]

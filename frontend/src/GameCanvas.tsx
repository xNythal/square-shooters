import { useEffect, useRef, useState } from 'react'

export default function GameCanvas({
  username,
  password,
}: {
  username: string
  password: string
}) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [pos, setPos] = useState({ x: 0, y: 0 })
  const wsRef = useRef<WebSocket>(null)
  const [worldInfo, setWorldInfo] = useState({ height: 0, width: 0 })

  useEffect(() => {
    const ws = new WebSocket('ws://localhost:8000/ws')
    wsRef.current = ws

    ws.onopen = () => {
      ws.send(JSON.stringify({ type: 'handshake', password, username }))
    }

    ws.onmessage = (msg) => {
      const data = JSON.parse(msg.data)
      switch (data.type) {
        case 'move':
          setPos({ x: data.x, y: data.y })
          break
        case 'handshake':
          setWorldInfo(data.world)
          console.log('Handshake data:', data)
          break
      }
    }

    return () => ws.close()
  }, [])

  useEffect(() => {
    const handleKey = (e: KeyboardEvent) => {
      let dx = 0,
        dy = 0
      const speed = 5

      if (e.key === 'w') dy -= speed
      if (e.key === 's') dy += speed
      if (e.key === 'a') dx -= speed
      if (e.key === 'd') dx += speed

      // local prediction
      setPos((prev) => {
        const newX = prev.x + dx
        const newY = prev.y + dy

        // send MoveCommand to server
        if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
          if (dx !== 0 || dy !== 0) {
            wsRef.current.send(JSON.stringify({ type: 'move', dx, dy }))
          }
        }

        return {
          x: Math.max(0, Math.min(newX, worldInfo.width)),
          y: Math.max(0, Math.min(newY, worldInfo.height)),
        }
      })
    }

    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [worldInfo])

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    let animationFrame: number

    const resize = () => {
      canvas.width = window.innerWidth
      canvas.height = window.innerHeight
    }

    resize()

    const draw = () => {
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      ctx.fillStyle = 'red'
      ctx.fillRect(pos.x, pos.y, 20, 20) // player square
      animationFrame = requestAnimationFrame(draw)
    }

    draw()
    return () => {
      cancelAnimationFrame(animationFrame)
      removeEventListener('resize', resize)
    }
  }, [pos])

  return <canvas ref={canvasRef} />
}

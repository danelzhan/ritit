"use client";

import { useEffect, useRef, useState } from "react";

export function Editor({ fileUuid }: { fileUuid: string }) {
  const socketRef = useRef<WebSocket | null>(null);
  const [content, setContent] = useState("");

  useEffect(() => {
    const socket = new WebSocket("ws://localhost:8080/ws");
    socketRef.current = socket;

    socket.addEventListener("message", (event) => {
      const message = JSON.parse(event.data);
      if (message.documentId !== fileUuid) {
        return;
      }

      console.log(message.content);
      setContent(message.content);
    });

    return () => {
      socket.close();
      socketRef.current = null;
    };
  }, [fileUuid]);

  useEffect(() => {
    const socket = socketRef.current;
    if (socket?.readyState !== WebSocket.OPEN) {
      return;
    }

    console.log("sent");
    const timerId = setTimeout(() => {
      const message = JSON.stringify({
        documentId: fileUuid,
        content,
        cursorIndex: 0,
      });
      socket.send(message);
      console.log(message);
    }, 500);

    return () => clearTimeout(timerId);
  }, [content, fileUuid]);

  return (
    <textarea
      id="content"
      name="content"
      rows={50}
      cols={40}
      value={content}
      onChange={(event) => setContent(event.target.value)}
    />
  );
}

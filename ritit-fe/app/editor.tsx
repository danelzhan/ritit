"use client";

import { useEffect, useRef, useState } from "react";

export function Editor() {

    const socketRef = useRef(null);
    const [content, setContent] = useState("");
    const [displayText, setDisplayText] = useState("");

    useEffect(() => {
        const ws = new WebSocket("ws://localhost:8080/ws");
        socketRef.current = ws;

        ws.addEventListener("message", (e) => {
            console.log(JSON.parse(e.data).content)
            setContent(JSON.parse(e.data).content)
        });
      
        return () => {
            ws.close()
            socketRef.current = null;
        }
    }, []);

    useEffect(() => {
        const ws = socketRef.current;
        var timerId
        if (ws?.readyState === WebSocket.OPEN) {
            console.log("sent")
            timerId = setTimeout(() => {
                ws.send(
                    JSON.stringify({
                        documentId: "1", 
                        content: content, 
                        cursorIndex: 0
                    }));
                console.log(JSON.stringify({
                            documentId: "1",
                            content: content,
                            cursorIndex: 0
                }))
            }, 500);
        }

        return () => clearTimeout(timerId);
        
    }, [content]);

    return (
        <textarea id="content" name="content" rows="50" cols="40"
        value={content} onChange={(e) => setContent(e.target.value)}/>
    );

}


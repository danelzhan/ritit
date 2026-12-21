"use client";

import { useEffect, useRef, useState } from "react";

export function Editor() {

    const socketRef = useRef(null);
    const [content, setContent] = useState("") 

    useEffect(() => {
        const ws = new WebSocket("ws://localhost:8080/ws");
        socketRef.current = ws;
      
        ws.onopen = () => ws.send(JSON.stringify({documentId: "1", content: "I love league of legends", cursorIndex:3}));
        ws.onmessage = (event) => {
            console.log(event.data)
            setContent(JSON.parse(event.data).content)
            console.log(content)
        };

        return () => {
            ws.close()
            socketRef.current = null;
        }
    }, []);


    return (
        <textarea id="content" name="content" rows="50" cols="40"
        value={content} onChange={(e) => setContent(e.target.value)}/>
    );

}

"use strict";

// VIEW: in-portal video interview. The Go backend only relays signalling
// messages over a WebSocket; audio and video travel directly between browsers
// (WebRTC). A public STUN server is used to discover network addresses.
document.addEventListener("DOMContentLoaded", async () => {

    await Portal.init({ roles: ["candidate", "recruiter"], active: "interviews" });

    const interviewId = window.location.pathname.split("/")[2];
    const message = document.getElementById("page-message");
    const status = document.getElementById("call-status");
    const localVideo = document.getElementById("local-video");
    const remoteVideo = document.getElementById("remote-video");
    const joinButton = document.getElementById("join-button");

    const ICE = { iceServers: [{ urls: "stun:stun.l.google.com:19302" }] };

    let info = null;
    let socket = null;
    let pc = null;
    let localStream = null;
    let leaving = false;

    function setStatus(text) { status.textContent = text; }

    function newConnection() {
        if (pc) { pc.close(); }

        pc = new RTCPeerConnection(ICE);
        localStream.getTracks().forEach((track) => pc.addTrack(track, localStream));

        pc.ontrack = (event) => {
            remoteVideo.srcObject = event.streams[0];
            document.getElementById("remote-label").textContent = info.counterpart || "Other participant";
        };

        pc.onicecandidate = (event) => {
            if (event.candidate) { send({ type: "candidate", candidate: event.candidate }); }
        };

        pc.onconnectionstatechange = () => {
            if (pc.connectionState === "connected") { setStatus("Connected."); }
            if (pc.connectionState === "failed") { setStatus("The connection failed. Leave and join again."); }
        };
    }

    function send(payload) {
        if (socket && socket.readyState === WebSocket.OPEN) { socket.send(JSON.stringify(payload)); }
    }

    async function makeOffer() {
        newConnection();
        const offer = await pc.createOffer();
        await pc.setLocalDescription(offer);
        send({ type: "offer", sdp: pc.localDescription });
    }

    async function onSignal(event) {
        const msg = JSON.parse(event.data);

        switch (msg.type) {
            case "joined":
                setStatus(msg.peers > 0 ? "Connecting..." : "Waiting for the other participant to join.");
                if (msg.peers > 0) { newConnection(); }
                break;
            case "peer-joined":
                setStatus("Other participant joined. Connecting...");
                await makeOffer();
                break;
            case "offer":
                newConnection();
                await pc.setRemoteDescription(msg.sdp);
                await pc.setLocalDescription(await pc.createAnswer());
                send({ type: "answer", sdp: pc.localDescription });
                break;
            case "answer":
                if (pc) { await pc.setRemoteDescription(msg.sdp); }
                break;
            case "candidate":
                if (pc) { try { await pc.addIceCandidate(msg.candidate); } catch (error) { /* stale candidate */ } }
                break;
            case "peer-left":
                remoteVideo.srcObject = null;
                document.getElementById("remote-label").textContent = "Waiting for the other participant";
                setStatus("The other participant left.");
                break;
            case "error":
                setStatus(msg.message);
                break;
        }
    }

    function leave() {
        leaving = true;
        if (socket) { socket.close(); }
        if (pc) { pc.close(); }
        if (localStream) { localStream.getTracks().forEach((t) => t.stop()); }
        localVideo.srcObject = null;
        remoteVideo.srcObject = null;
        ["mic-button", "cam-button", "leave-button"].forEach((id) => { document.getElementById(id).disabled = true; });
        joinButton.disabled = false;
        setStatus("You left the interview.");
    }

    async function join() {
        if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
            Portal.showMessage(message, "Your browser cannot use the camera here. Video needs https or localhost.", "error");
            return;
        }

        joinButton.disabled = true;
        leaving = false;

        try {
            localStream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true });
        } catch (error) {
            Portal.showMessage(message, "Camera or microphone access was refused.", "error");
            joinButton.disabled = false;
            return;
        }

        Portal.showMessage(message, "");
        localVideo.srcObject = localStream;

        const scheme = window.location.protocol === "https:" ? "wss" : "ws";
        const token = encodeURIComponent(Portal.getToken());
        socket = new WebSocket(`${scheme}://${window.location.host}/ws/interviews/${encodeURIComponent(interviewId)}?access_token=${token}`);

        socket.onmessage = onSignal;
        socket.onopen = () => {
            ["mic-button", "cam-button", "leave-button"].forEach((id) => { document.getElementById(id).disabled = false; });
            setStatus("Connected to the interview room.");
        };
        socket.onclose = () => {
            if (!leaving) {
                setStatus("Disconnected from the interview room. The room may be closed or full.");
                leave();
            }
        };
    }

    document.getElementById("mic-button").addEventListener("click", (event) => {
        const track = localStream.getAudioTracks()[0];
        track.enabled = !track.enabled;
        event.target.textContent = track.enabled ? "Mute microphone" : "Unmute microphone";
    });

    document.getElementById("cam-button").addEventListener("click", (event) => {
        const track = localStream.getVideoTracks()[0];
        track.enabled = !track.enabled;
        event.target.textContent = track.enabled ? "Turn camera off" : "Turn camera on";
    });

    joinButton.addEventListener("click", join);
    document.getElementById("leave-button").addEventListener("click", leave);
    window.addEventListener("beforeunload", () => { leaving = true; if (socket) { socket.close(); } });

    try {
        info = (await Portal.api(`/api/v1/interviews/${encodeURIComponent(interviewId)}`)).data;

        document.getElementById("room-title").textContent = `${info.job_title} interview`;
        document.getElementById("room-subtitle").textContent =
            `With ${info.counterpart} - ${Portal.fmtDateTime(info.starts_at)}`;
        document.getElementById("back-link").href = info.role === "recruiter" ? "/recruiter/interviews" : "/candidate/interviews";

        if (info.can_join) {
            setStatus("The room is open. Select Join interview.");
        } else {
            joinButton.disabled = true;
            setStatus(info.status !== "scheduled"
                ? `This interview is ${Portal.label(info.status)}.`
                : `The room opens at ${Portal.fmtDateTime(info.join_opens_at)} and closes at ${Portal.fmtDateTime(info.join_closes_at)}.`);
        }
    } catch (error) {
        joinButton.disabled = true;
        Portal.showMessage(message, error.message, "error");
    }
});

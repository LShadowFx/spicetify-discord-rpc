/**
 * Spicetify Discord RPC (Enterprise Quality)
 * @author Luchi
 * @description Bridge entre Spotify (Local) y Discord IPC Pipeline
 * @version 1.1.0
 */

(function SpicetifyRPC() {
    // Verificar inyección de Spicetify
    if (!Spicetify || !Spicetify.Player || !Spicetify.Player.data) {
        setTimeout(SpicetifyRPC, 500);
        return;
    }

    console.log("%c[Discord RPC]%c Initializing bridge...", "color: #1DB954; font-weight: bold", "color: inherit");

    let ws = null;
    let reconnectTimer = null;

    /**
     * Establece o restablece la conexion con Golang Sidecar
     */
    function connect() {
        if (ws && ws.readyState === WebSocket.OPEN) return;
        
        ws = new WebSocket("ws://127.0.0.1:8410/ws");

        ws.onopen = () => {
            console.log("%c[Discord RPC]%c Connected to local Go Sidecar 🚀", "color: #1DB954; font-weight: bold", "color: inherit");
            sendUpdate();
        };

        ws.onclose = () => {
            ws = null;
            clearTimeout(reconnectTimer);
            reconnectTimer = setTimeout(connect, 5000);
        };

        ws.onerror = () => {
            // Silencioso para evitar spamming en devtools
        };
    }

    /**
     * Empaqueta el Metadata de Spicetify y lo despacha
     */
    function sendUpdate() {
        if (!ws || ws.readyState !== WebSocket.OPEN) return;

        const data = Spicetify.Player.data;
        // Compatibilidad para versiones nuevas y antiguas de Spicetify (.item o .track)
        const track = data ? (data.item || data.track) : null;
        
        if (!track) return;

        const meta = track.metadata;

        // Limpiar URI y strings
        let trackName = meta.title || "Unknown Song";
        let artistName = meta.artist_name || "Unknown Artist";
        let albumName = meta.album_title || "";
        
        // Spotify a menudo usa 'spotify:image:KEY', necesitamos armar el link HTTPS
        let imageUrl = meta.image_xlarge_url || meta.image_url || "";
        if (imageUrl.startsWith("spotify:image:")) {
            imageUrl = `https://i.scdn.co/image/${imageUrl.split(":")[2]}`;
        }

        const payload = {
            title: trackName,
            artist: artistName,
            album: albumName,
            duration: parseInt(meta.duration) || 0,
            progress: Spicetify.Player.getProgress() || 0,
            isPaused: !Spicetify.Player.isPlaying(),
            image: imageUrl,
            url: track.uri ? `https://open.spotify.com/track/${track.uri.split(":")[2]}` : ""
        };

        ws.send(JSON.stringify(payload));
    }

    // Inicializar conexión
    connect();

    // Event Listeners principales de Spotify
    Spicetify.Player.addEventListener("songchange", sendUpdate);
    Spicetify.Player.addEventListener("onplaypause", sendUpdate);

    // Emitimos el progreso contínuamente (cada 2 seg) para que Go dibuje tu barra de progreso
    setInterval(() => {
        if (!Spicetify.Player.isPlaying()) return;
        sendUpdate();
    }, 2000);

})();

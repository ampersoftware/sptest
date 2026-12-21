/**
 * sptest fake of the Socket extension (socket.inc).
 *
 * Include it in a test file after the plugin. The real socket.inc must be on
 * the include path (through "includes" in sptest.json), since the plugin
 * compiles against it:
 *
 *     #include "myplugin.sp"
 *     #include <sptest>
 *     #include <sptest/socket>
 *
 * Both the SocketCreate natives and the Socket methodmap work. Sockets are
 * real handles (delete and CloseHandle work), and the natives raise the
 * extension's errors: sending on a socket that is not connected, connecting
 * one that is, listening without Bind, and so on.
 *
 * No connection leaves the server: the test plays the remote side. A socket
 * the plugin connects waits until SocketFake_Accept or SocketFake_Refuse
 * answers it, SocketFake_Incoming connects to a listening one, and
 * SocketFake_Receive, SocketFake_Disconnect and SocketFake_Error do what the
 * remote side or the network would. Each runs the plugin's callback straight
 * away. What the plugin sends is recorded, byte for byte, and read with
 * SocketFake_GetSent and SocketFake_GetSend. Sends complete on the next frame
 * (SPTest_Wait), when the SendqueueEmpty callback runs.
 *
 * As in the extension, SocketIsConnected (and Socket.Connected) tells whether
 * the socket is open: true from the moment the plugin connects it, before the
 * connection completes, until the plugin disconnects it, even after the
 * remote side closes it or an error ends it. The extension registers no
 * library.
 */

#if defined _sptest_socket_included
    #endinput
#endif
#define _sptest_socket_included

#include <sptest>
#include <socket>

/** The most bytes the extension passes to one receive callback. */
#define SPTEST_SOCKET_RECEIVE_CHUNK 16384

/** What errno a refused connection carries on Linux (ECONNREFUSED). */
#define SPTEST_SOCKET_ECONNREFUSED  111

/** Every socket the plugin created, and those SocketFake_Incoming spawned, oldest first: StringMaps of their state. */
static ArrayList g_SptestSockets;
static char      g_SptestSocketHostName[256];
static bool      g_SptestSocketFrameQueued;

/* ---------------------------------------------------------- for tests -- */

/*
 * A socket is named by its index, in the order the plugin created them (the
 * child sockets of SocketFake_Incoming included), or by a negative number
 * counting back from the last (-1). A socket stays listed after the plugin
 * closes its handle, so what it sent can still be read.
 */

/**
 * Returns how many sockets there are: those the plugin created and those
 * SocketFake_Incoming spawned.
 */
stock int        SocketFake_SocketCount()
{
    return g_SptestSockets.Length;
}

/**
 * Returns the index of the last socket the plugin connected to host and port
 * (0 for any port), or -1 if there is none. A socket SocketFake_Incoming
 * spawned is found by the remote IP and port it gave.
 */
stock int SocketFake_FindSocket(const char[] host, int port = 0)
{
    for (int i = g_SptestSockets.Length - 1; i >= 0; i--)
    {
        StringMap state = g_SptestSockets.Get(i);
        char      remote[256];
        int       remotePort;
        if (state.GetString("host", remote, sizeof(remote)) && StrEqual(remote, host, false)
            && state.GetValue("port", remotePort) && (port == 0 || port == remotePort))
        {
            return i;
        }
    }
    return -1;
}

/**
 * Returns a socket's handle, as the plugin holds it. It is no longer valid
 * once the plugin closed it (see SocketFake_IsClosed).
 */
stock Socket SocketFake_GetSocket(int socket = -1)
{
    Socket handle;
    SptestSocket_State(socket).GetValue("handle", handle);
    return handle;
}

/**
 * Returns whether the plugin closed a socket's handle.
 */
stock bool SocketFake_IsClosed(int socket = -1)
{
    return SptestSocket_Closed(SptestSocket_State(socket));
}

/**
 * Returns whether a socket waits for SocketFake_Accept or SocketFake_Refuse
 * to answer the connection the plugin started.
 */
stock bool SocketFake_IsConnecting(int socket = -1)
{
    return SptestSocket_Flag(SptestSocket_State(socket), "connecting");
}

/**
 * Returns whether a socket listens for connections, which
 * SocketFake_Incoming makes.
 */
stock bool SocketFake_IsListening(int socket = -1)
{
    return SptestSocket_Flag(SptestSocket_State(socket), "listening");
}

/**
 * Copies the host the plugin connected a socket to, or the remote IP a
 * socket SocketFake_Incoming spawned came from.
 *
 * @return              The port, or 0 if the socket has no remote side.
 */
stock int SocketFake_GetRemote(int socket, char[] host, int maxlength)
{
    StringMap state = SptestSocket_State(socket);
    int       port;
    if (!state.GetString("host", host, maxlength))
    {
        host[0] = '\0';
    }
    state.GetValue("port", port);
    return port;
}

/**
 * Copies the hostname the plugin bound a socket to.
 *
 * @return              The port, or -1 if the plugin did not bind it.
 */
stock int SocketFake_GetBound(int socket, char[] host, int maxlength)
{
    StringMap state = SptestSocket_State(socket);
    int       port  = -1;
    if (!state.GetString("bindHost", host, maxlength))
    {
        host[0] = '\0';
        return -1;
    }
    state.GetValue("bindPort", port);
    return port;
}

/**
 * Returns the value the plugin last set for an option of a socket with
 * SocketSetOption, or 0 if it set none.
 */
stock int SocketFake_GetOption(int socket, SocketOption option)
{
    char key[16];
    Format(key, sizeof(key), "option%d", option);
    int value;
    SptestSocket_State(socket).GetValue(key, value);
    return value;
}

/**
 * Completes the connection the plugin started on a socket, running its
 * connect callback now. Fails the test if the socket is not connecting.
 */
stock void SocketFake_Accept(int socket = -1)
{
    StringMap state = SptestSocket_Connecting(socket, "SocketFake_Accept");
    state.SetValue("connecting", false);
    state.SetValue("established", true);
    SptestSocket_Fire(state, "connect");
}

/**
 * Fails the connection the plugin started on a socket, running its error
 * callback now with CONNECT_ERROR and errorNum. Fails the test if the socket
 * is not connecting.
 */
stock void SocketFake_Refuse(int socket = -1, int errorNum = SPTEST_SOCKET_ECONNREFUSED)
{
    StringMap state = SptestSocket_Connecting(socket, "SocketFake_Refuse");
    state.SetValue("connecting", false);
    SptestSocket_FireError(state, CONNECT_ERROR, errorNum);
}

/**
 * Sends data to a socket from the remote side, running its receive callback
 * now: once for every 16384 bytes, as the extension reads them. Give size to
 * send bytes past a 0. Fails the test unless the socket is connected.
 */
stock void SocketFake_Receive(int socket, const char[] data, int size = -1)
{
    StringMap state = SptestSocket_Established(socket, "SocketFake_Receive");
    if (size < 0)
    {
        size = strlen(data);
    }
    Function callback = SptestSocket_Callback(state, "receive");
    for (int start = 0; start < size && callback != INVALID_FUNCTION && !SptestSocket_Closed(state); start += SPTEST_SOCKET_RECEIVE_CHUNK)
    {
        int length = size - start;
        if (length > SPTEST_SOCKET_RECEIVE_CHUNK)
        {
            length = SPTEST_SOCKET_RECEIVE_CHUNK;
        }
        char[] chunk = new char[length + 1];
        for (int i = 0; i < length; i++)
        {
            chunk[i] = data[start + i];
        }
        Call_StartFunction(null, callback);
        Call_PushCell(SptestSocket_Handle(state));
        Call_PushStringEx(chunk, length + 1, SM_PARAM_STRING_COPY | SM_PARAM_STRING_BINARY, 0);
        Call_PushCell(length);
        Call_PushCell(SptestSocket_Arg(state));
        Call_Finish();
        callback = SptestSocket_Callback(state, "receive");
    }
}

/**
 * Closes a socket's connection from the remote side, running its disconnect
 * callback now. Fails the test unless the socket is connected.
 */
stock void SocketFake_Disconnect(int socket = -1)
{
    StringMap state = SptestSocket_Established(socket, "SocketFake_Disconnect");
    state.SetValue("established", false);
    SptestSocket_Fire(state, "disconnect");
}

/**
 * Ends a socket with an error, running its error callback now with errorType
 * (such as RECV_ERROR or SEND_ERROR) and errorNum, the errno.
 */
stock void SocketFake_Error(int socket, int errorType, int errorNum = 0)
{
    StringMap state = SptestSocket_State(socket);
    SptestSocket_Open(state, socket, "SocketFake_Error");
    state.SetValue("connecting", false);
    state.SetValue("established", false);
    SptestSocket_FireError(state, errorType, errorNum);
}

/**
 * Connects to a listening socket from remoteIP and remotePort, running its
 * incoming callback now with a new, connected child socket. Fails the test
 * unless the socket listens.
 *
 * @return              The index of the child socket.
 */
stock int SocketFake_Incoming(int socket, const char[] remoteIP, int remotePort)
{
    StringMap state = SptestSocket_State(socket);
    SptestSocket_Open(state, socket, "SocketFake_Incoming");
    if (!SptestSocket_Flag(state, "listening"))
    {
        SPTest_Fail("SocketFake_Incoming: socket %d does not listen (the plugin calls SocketListen)", socket);
    }
    StringMap child = SptestSocket_New(SOCKET_TCP);
    child.SetValue("open", true);
    child.SetValue("established", true);
    child.SetString("host", remoteIP);
    child.SetValue("port", remotePort);

    Function callback = SptestSocket_Callback(state, "incoming");
    Call_StartFunction(null, callback);
    Call_PushCell(SptestSocket_Handle(state));
    Call_PushCell(SptestSocket_Handle(child));
    Call_PushString(remoteIP);
    Call_PushCell(remotePort);
    Call_PushCell(SptestSocket_Arg(state));
    Call_Finish();
    return SptestSocket_Index(child);
}

/**
 * Copies every byte the plugin sent through a socket, since it was created or
 * SocketFake_ClearSent cleared them, in order.
 *
 * @return              Bytes copied.
 */
stock int SocketFake_GetSent(int socket, char[] buffer, int maxlength)
{
    ArrayList sent;
    SptestSocket_State(socket).GetValue("sent", sent);
    return SptestSocket_Copy(sent, 0, sent.Length, buffer, maxlength);
}

/**
 * Returns how many bytes the plugin sent through a socket, since it was
 * created or SocketFake_ClearSent cleared them.
 */
stock int SocketFake_SentLength(int socket = -1)
{
    ArrayList sent;
    SptestSocket_State(socket).GetValue("sent", sent);
    return sent.Length;
}

/**
 * Returns how many times the plugin called Send or SendTo on a socket, since
 * it was created or SocketFake_ClearSent cleared them.
 */
stock int SocketFake_SendCount(int socket = -1)
{
    ArrayList sends;
    SptestSocket_State(socket).GetValue("sends", sends);
    return sends.Length;
}

/**
 * Copies the bytes one Send or SendTo of the plugin sent, by its index on the
 * socket, or a negative number counting back from the last (-1).
 *
 * @return              Bytes copied.
 */
stock int SocketFake_GetSend(int socket, int send, char[] buffer, int maxlength)
{
    StringMap sent = SptestSocket_Send(socket, send);
    ArrayList data;
    sent.GetValue("data", data);
    return SptestSocket_Copy(data, 0, data.Length, buffer, maxlength);
}

/**
 * Copies where one Send or SendTo of the plugin went: the host SendTo gave,
 * or the one the socket is connected to.
 *
 * @return              The port.
 */
stock int SocketFake_GetSendTarget(int socket, int send, char[] host, int maxlength)
{
    StringMap sent = SptestSocket_Send(socket, send);
    int       port;
    sent.GetString("host", host, maxlength);
    sent.GetValue("port", port);
    return port;
}

/**
 * Forgets what the plugin sent through a socket so far, so the next
 * SocketFake_GetSent reads only what it sends after.
 */
stock void SocketFake_ClearSent(int socket = -1)
{
    StringMap state = SptestSocket_State(socket);
    ArrayList sent, sends;
    state.GetValue("sent", sent);
    state.GetValue("sends", sends);
    sent.Clear();
    for (int i = 0; i < sends.Length; i++)
    {
        StringMap one = sends.Get(i);
        ArrayList data;
        one.GetValue("data", data);
        delete data;
        delete one;
    }
    sends.Clear();
}

/**
 * Fails the test unless the plugin sent text through a socket, as part of
 * what it sent since the socket was created or SocketFake_ClearSent.
 */
stock void SocketFake_AssertSent(int socket, const char[] text)
{
    ArrayList sent;
    SptestSocket_State(socket).GetValue("sent", sent);
    char made[512];
    SptestSocket_Copy(sent, 0, sent.Length, made, sizeof(made));
    SPTest_Assert(SptestSocket_Contains(sent, text), "expected socket %d to have sent \"%s\", it sent \"%s\"",
                  socket, text, made);
}

/**
 * Fails the test if the plugin sent text through a socket, as part of what it
 * sent since the socket was created or SocketFake_ClearSent.
 */
stock void SocketFake_AssertNotSent(int socket, const char[] text)
{
    ArrayList sent;
    SptestSocket_State(socket).GetValue("sent", sent);
    char made[512];
    SptestSocket_Copy(sent, 0, sent.Length, made, sizeof(made));
    SPTest_Assert(!SptestSocket_Contains(sent, text), "expected socket %d not to have sent \"%s\", it sent \"%s\"",
                  socket, text, made);
}

/**
 * Sets what SocketGetHostName reports as the server's hostname ("sptest" by
 * default).
 */
stock void SocketFake_SetHostName(const char[] name)
{
    strcopy(g_SptestSocketHostName, sizeof(g_SptestSocketHostName), name);
}

/* ---------------------------------------------------------- internals -- */

/** Creates the state of a socket and the handle the plugin gets for it. */
static StringMap SptestSocket_New(SocketType protocol)
{
    StringMap state  = new StringMap();
    StringMap handle = new StringMap();
    handle.SetValue("sptest_socket", state);
    state.SetValue("handle", handle);
    state.SetValue("protocol", protocol);
    state.SetValue("sent", new ArrayList());
    state.SetValue("sends", new ArrayList());
    g_SptestSockets.Push(state);
    return state;
}

/** The state behind a handle, raising the extension's error for a handle that is not a socket. */
static StringMap SptestSocket_Read(Handle handle)
{
    StringMap state;
    if (handle == null || !IsValidHandle(handle) || !view_as<StringMap>(handle).GetValue("sptest_socket", state))
    {
        ThrowError("Invalid handle: %i", handle);
    }
    return state;
}

/** The state of the socket a test names, failing the test for one there is not. */
static StringMap SptestSocket_State(int socket)
{
    int count = g_SptestSockets.Length;
    int index = socket < 0 ? socket + count : socket;
    if (index < 0 || index >= count)
    {
        SPTest_Fail("Socket: there is no socket %d (there are %d)", socket, count);
    }
    return g_SptestSockets.Get(index);
}

static int SptestSocket_Index(StringMap state)
{
    return g_SptestSockets.FindValue(state);
}

static Socket SptestSocket_Handle(StringMap state)
{
    Socket handle;
    state.GetValue("handle", handle);
    return handle;
}

/** Whether the plugin closed the socket's handle: it no longer leads back to the state. */
static bool SptestSocket_Closed(StringMap state)
{
    Handle    handle = SptestSocket_Handle(state);
    StringMap behind;
    return !IsValidHandle(handle) || !view_as<StringMap>(handle).GetValue("sptest_socket", behind) || behind != state;
}

static bool SptestSocket_Flag(StringMap state, const char[] key)
{
    bool value;
    state.GetValue(key, value);
    return value;
}

static any SptestSocket_Arg(StringMap state)
{
    any arg;
    state.GetValue("arg", arg);
    return arg;
}

static SocketType SptestSocket_Protocol(StringMap state)
{
    SocketType protocol;
    state.GetValue("protocol", protocol);
    return protocol;
}

/** Fails the test if the plugin closed the socket. */
static void SptestSocket_Open(StringMap state, int socket, const char[] caller)
{
    if (SptestSocket_Closed(state))
    {
        SPTest_Fail("%s: the plugin closed socket %d", caller, socket);
    }
}

/** The state of a socket that waits for its connection to be answered. */
static StringMap SptestSocket_Connecting(int socket, const char[] caller)
{
    StringMap state = SptestSocket_State(socket);
    SptestSocket_Open(state, socket, caller);
    if (!SptestSocket_Flag(state, "connecting"))
    {
        SPTest_Fail("%s: socket %d is not connecting (the plugin calls SocketConnect)", caller, socket);
    }
    return state;
}

/** The state of a socket with a connection to the remote side. */
static StringMap SptestSocket_Established(int socket, const char[] caller)
{
    StringMap state = SptestSocket_State(socket);
    SptestSocket_Open(state, socket, caller);
    if (!SptestSocket_Flag(state, "established"))
    {
        if (SptestSocket_Flag(state, "connecting"))
        {
            SPTest_Fail("%s: socket %d is still connecting (SocketFake_Accept it first)", caller, socket);
        }
        SPTest_Fail("%s: socket %d is not connected", caller, socket);
    }
    return state;
}

static void SptestSocket_SetCallback(StringMap state, const char[] key, Function callback)
{
    DataPack pack;
    if (state.GetValue(key, pack))
    {
        delete pack;
    }
    pack = new DataPack();
    pack.WriteFunction(callback);
    state.SetValue(key, pack);
}

static Function SptestSocket_Callback(StringMap state, const char[] key)
{
    DataPack pack;
    if (!state.GetValue(key, pack))
    {
        return INVALID_FUNCTION;
    }
    pack.Reset();
    return pack.ReadFunction();
}

/** Runs a callback that takes the socket and its argument: connect, disconnect, sendqueue. */
static void SptestSocket_Fire(StringMap state, const char[] key)
{
    Function callback = SptestSocket_Callback(state, key);
    if (callback == INVALID_FUNCTION)
    {
        return;
    }
    Call_StartFunction(null, callback);
    Call_PushCell(SptestSocket_Handle(state));
    Call_PushCell(SptestSocket_Arg(state));
    Call_Finish();
}

static void SptestSocket_FireError(StringMap state, int errorType, int errorNum)
{
    Function callback = SptestSocket_Callback(state, "error");
    if (callback == INVALID_FUNCTION)
    {
        return;
    }
    Call_StartFunction(null, callback);
    Call_PushCell(SptestSocket_Handle(state));
    Call_PushCell(errorType);
    Call_PushCell(errorNum);
    Call_PushCell(SptestSocket_Arg(state));
    Call_Finish();
}

/** One Send or SendTo of a socket, by index or counting back from the last. */
static StringMap SptestSocket_Send(int socket, int send)
{
    ArrayList sends;
    SptestSocket_State(socket).GetValue("sends", sends);
    int count = sends.Length;
    int index = send < 0 ? send + count : send;
    if (index < 0 || index >= count)
    {
        SPTest_Fail("Socket: socket %d has no send %d (the plugin sent %d times)", socket, send, count);
    }
    return sends.Get(index);
}

/** Copies count bytes of bytes from start into buffer, 0-terminated, returning how many fit. */
static int SptestSocket_Copy(ArrayList bytes, int start, int count, char[] buffer, int maxlength)
{
    if (maxlength <= 0)
    {
        return 0;
    }
    int copied = count < maxlength - 1 ? count : maxlength - 1;
    for (int i = 0; i < copied; i++)
    {
        buffer[i] = bytes.Get(start + i);
    }
    buffer[copied] = '\0';
    return copied;
}

static bool SptestSocket_Contains(ArrayList bytes, const char[] text)
{
    int length = strlen(text);
    for (int start = 0; start + length <= bytes.Length; start++)
    {
        int i;
        while (i < length && bytes.Get(start + i) == text[i])
        {
            i++;
        }
        if (i == length)
        {
            return true;
        }
    }
    return false;
}

/** Records size bytes of data (up to the 0 when size is -1) as sent to host and port. */
static void SptestSocket_Record(StringMap state, const char[] data, int size, const char[] host, int port)
{
    if (size < 0)
    {
        size = strlen(data);
    }
    ArrayList sent, sends;
    state.GetValue("sent", sent);
    state.GetValue("sends", sends);
    ArrayList bytes = new ArrayList();
    for (int i = 0; i < size; i++)
    {
        int c = data[i] & 0xFF;
        sent.Push(c);
        bytes.Push(c);
    }
    StringMap one = new StringMap();
    one.SetValue("data", bytes);
    one.SetString("host", host);
    one.SetValue("port", port);
    sends.Push(one);

    int pending;
    state.GetValue("pending", pending);
    state.SetValue("pending", pending + 1);
    SptestSocket_QueueFrame();
}

static void SptestSocket_QueueFrame()
{
    if (g_SptestSocketFrameQueued)
    {
        return;
    }
    g_SptestSocketFrameQueued = true;
    RequestFrame(SptestSocket_Frame);
}

/** Completes the sends of every socket, running the SendqueueEmpty callbacks, as the extension does on a later frame. */
static void SptestSocket_Frame(any unused)
{
    g_SptestSocketFrameQueued = false;
    for (int i = 0; i < g_SptestSockets.Length; i++)
    {
        StringMap state = g_SptestSockets.Get(i);
        int       pending;
        state.GetValue("pending", pending);
        bool due = SptestSocket_Flag(state, "emptyDue");
        state.SetValue("pending", 0);
        state.SetValue("emptyDue", false);
        if ((pending > 0 || due) && !SptestSocket_Closed(state))
        {
            SptestSocket_Fire(state, "sendqueue");
        }
    }
}

static void SptestSocket_CheckPort(int port)
{
    if (port < 0 || port > 65535)
    {
        ThrowError("Invalid port specified");
    }
}

/* ------------------------------------------------------------ natives -- */

static bool SptestSocket_IsConnected(Handle socket)
{
    return SptestSocket_Flag(SptestSocket_Read(socket), "open");
}

static Socket SptestSocket_Create(SocketType protocol, Function efunc)
{
    if (protocol != SOCKET_TCP && protocol != SOCKET_UDP)
    {
        ThrowError("Invalid protocol specified");
    }
    if (efunc == INVALID_FUNCTION)
    {
        ThrowError("Invalid error callback specified");
    }
    StringMap state = SptestSocket_New(protocol);
    SptestSocket_SetCallback(state, "error", efunc);
    return SptestSocket_Handle(state);
}

static bool SptestSocket_Bind(Handle socket, const char[] hostname, int port)
{
    StringMap state = SptestSocket_Read(socket);
    SptestSocket_CheckPort(port);
    if (state.ContainsKey("bindHost"))
    {
        return false;
    }
    state.SetString("bindHost", hostname);
    state.SetValue("bindPort", port);
    return true;
}

static void SptestSocket_Connect(Handle socket, Function cfunc, Function rfunc, Function dfunc, const char[] hostname,
                                 int port)
{
    StringMap state = SptestSocket_Read(socket);
    if (cfunc == INVALID_FUNCTION)
    {
        ThrowError("Invalid connect callback specified");
    }
    if (rfunc == INVALID_FUNCTION)
    {
        ThrowError("Invalid receive callback specified");
    }
    if (dfunc == INVALID_FUNCTION)
    {
        ThrowError("Invalid disconnect callback specified");
    }
    SptestSocket_CheckPort(port);
    if (SptestSocket_Flag(state, "open"))
    {
        ThrowError("Socket is already connected");
    }
    SptestSocket_SetCallback(state, "connect", cfunc);
    SptestSocket_SetCallback(state, "receive", rfunc);
    SptestSocket_SetCallback(state, "disconnect", dfunc);
    state.SetString("host", hostname);
    state.SetValue("port", port);
    state.SetValue("open", true);
    state.SetValue("connecting", true);
    state.SetValue("established", false);
}

static bool SptestSocket_Disconnect(Handle socket)
{
    StringMap state = SptestSocket_Read(socket);
    if (!SptestSocket_Flag(state, "open"))
    {
        ThrowError("Socket is not connected/listening");
    }
    state.SetValue("open", false);
    state.SetValue("connecting", false);
    state.SetValue("established", false);
    return true;
}

static bool SptestSocket_Listen(Handle socket, Function ifunc)
{
    StringMap state = SptestSocket_Read(socket);
    if (SptestSocket_Protocol(state) != SOCKET_TCP)
    {
        ThrowError("The socket must use the TCP/SOCK_STREAM protocol");
    }
    if (ifunc == INVALID_FUNCTION)
    {
        ThrowError("Invalid incoming callback specified");
    }
    if (SptestSocket_Flag(state, "open"))
    {
        ThrowError("Socket is already open");
    }
    SptestSocket_SetCallback(state, "incoming", ifunc);
    if (!state.ContainsKey("bindHost"))
    {
        return false;
    }
    state.SetValue("listening", true);
    return true;
}

static void SptestSocket_SendData(Handle socket, const char[] data, int size)
{
    StringMap state = SptestSocket_Read(socket);
    if (!SptestSocket_Flag(state, "open"))
    {
        ThrowError("Can't send, socket is not connected");
    }
    char host[256];
    int  port;
    state.GetString("host", host, sizeof(host));
    state.GetValue("port", port);
    SptestSocket_Record(state, data, size, host, port);
}

static void SptestSocket_SendTo(Handle socket, const char[] data, int size, const char[] hostname, int port)
{
    StringMap state = SptestSocket_Read(socket);
    if (SptestSocket_Protocol(state) == SOCKET_TCP)
    {
        ThrowError("This native doesn't support connection orientated protocols");
    }
    state.SetValue("open", true);
    SptestSocket_Record(state, data, size, hostname, port);
}

static int SptestSocket_SetOption(Handle socket, SocketOption option, int value)
{
    if (option == ConcatenateCallbacks || option == ForceFrameLock || option == CallbacksPerFrame || option == DebugMode)
    {
        return 0;
    }
    StringMap state = SptestSocket_Read(socket);
    char      key[16];
    Format(key, sizeof(key), "option%d", option);
    state.SetValue(key, value);
    if (SptestSocket_Flag(state, "open")
        && (option == SocketOOBInline || option == SocketReceiveTimeout || option == SocketSendTimeout || option > DebugMode))
    {
        return 0;
    }
    return 1;
}

static void SptestSocket_SetReceiveCallback(Handle socket, Function rfunc)
{
    SptestSocket_SetCallback(SptestSocket_Read(socket), "receive", rfunc);
}

static void SptestSocket_SetSendqueueEmptyCallback(Handle socket, Function sfunc)
{
    StringMap state = SptestSocket_Read(socket);
    SptestSocket_SetCallback(state, "sendqueue", sfunc);
    int pending;
    state.GetValue("pending", pending);
    if (pending == 0)
    {
        state.SetValue("emptyDue", true);
        SptestSocket_QueueFrame();
    }
}

static void SptestSocket_SetDisconnectCallback(Handle socket, Function dfunc)
{
    SptestSocket_SetCallback(SptestSocket_Read(socket), "disconnect", dfunc);
}

static void SptestSocket_SetErrorCallback(Handle socket, Function efunc)
{
    SptestSocket_SetCallback(SptestSocket_Read(socket), "error", efunc);
}

static void SptestSocket_SetArg(Handle socket, any arg)
{
    SptestSocket_Read(socket).SetValue("arg", arg);
}

static int SptestSocket_GetHostName(char[] dest, int destLen)
{
    strcopy(dest, destLen, g_SptestSocketHostName);
    return 1;
}

public void __sptest_setup_socket()
{
    g_SptestSockets = new ArrayList();
    strcopy(g_SptestSocketHostName, sizeof(g_SptestSocketHostName), "sptest");
    g_SptestSocketFrameQueued = false;

    SPTest_MockNativeIfUsed("SocketIsConnected", SptestSocket_IsConnected);
    SPTest_MockNativeIfUsed("SocketCreate", SptestSocket_Create);
    SPTest_MockNativeIfUsed("SocketBind", SptestSocket_Bind);
    SPTest_MockNativeIfUsed("SocketConnect", SptestSocket_Connect);
    SPTest_MockNativeIfUsed("SocketDisconnect", SptestSocket_Disconnect);
    SPTest_MockNativeIfUsed("SocketListen", SptestSocket_Listen);
    SPTest_MockNativeIfUsed("SocketSend", SptestSocket_SendData);
    SPTest_MockNativeIfUsed("SocketSendTo", SptestSocket_SendTo);
    SPTest_MockNativeIfUsed("SocketSetOption", SptestSocket_SetOption);
    SPTest_MockNativeIfUsed("SocketSetReceiveCallback", SptestSocket_SetReceiveCallback);
    SPTest_MockNativeIfUsed("SocketSetSendqueueEmptyCallback", SptestSocket_SetSendqueueEmptyCallback);
    SPTest_MockNativeIfUsed("SocketSetDisconnectCallback", SptestSocket_SetDisconnectCallback);
    SPTest_MockNativeIfUsed("SocketSetErrorCallback", SptestSocket_SetErrorCallback);
    SPTest_MockNativeIfUsed("SocketSetArg", SptestSocket_SetArg);
    SPTest_MockNativeIfUsed("SocketGetHostName", SptestSocket_GetHostName);

    SPTest_MockNativeIfUsed("Socket.Socket", SptestSocket_Create);
    SPTest_MockNativeIfUsed("Socket.Bind", SptestSocket_Bind);
    SPTest_MockNativeIfUsed("Socket.Connect", SptestSocket_Connect);
    SPTest_MockNativeIfUsed("Socket.Disconnect", SptestSocket_Disconnect);
    SPTest_MockNativeIfUsed("Socket.Listen", SptestSocket_Listen);
    SPTest_MockNativeIfUsed("Socket.Send", SptestSocket_SendData);
    SPTest_MockNativeIfUsed("Socket.SendTo", SptestSocket_SendTo);
    SPTest_MockNativeIfUsed("Socket.SetOption", SptestSocket_SetOption);
    SPTest_MockNativeIfUsed("Socket.SetReceiveCallback", SptestSocket_SetReceiveCallback);
    SPTest_MockNativeIfUsed("Socket.SetSendqueueEmptyCallback", SptestSocket_SetSendqueueEmptyCallback);
    SPTest_MockNativeIfUsed("Socket.SetDisconnectCallback", SptestSocket_SetDisconnectCallback);
    SPTest_MockNativeIfUsed("Socket.SetErrorCallback", SptestSocket_SetErrorCallback);
    SPTest_MockNativeIfUsed("Socket.SetArg", SptestSocket_SetArg);
    SPTest_MockNativeIfUsed("Socket.GetHostName", SptestSocket_GetHostName);
    SPTest_MockNativeIfUsed("Socket.Connected.get", SptestSocket_IsConnected);
}

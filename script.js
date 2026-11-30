const authScreen = document.getElementById("auth-screen");
const chatScreen = document.getElementById("chat-screen");
const authTabs = document.querySelectorAll(".auth-tab");
const authUsername = document.getElementById("auth-username");
const authPassword = document.getElementById("auth-password");
const authError = document.getElementById("auth-error");
const authSubmit = document.getElementById("auth-submit");

let authMode = "login"; // "login" или "register"

authTabs.forEach((tab) => {
    tab.addEventListener("click", () => {
        authMode = tab.dataset.mode;
        authTabs.forEach((t) => t.classList.toggle("active", t === tab));
        authSubmit.textContent = authMode === "login" ? "Войти" : "Зарегистрироваться";
        authError.style.display = "none";
    });
});

authSubmit.addEventListener("click", async () => {
    const username = authUsername.value;
    const password = authPassword.value;
    if (!username || !password) {
        return;
    }
    try {
        const response = await fetch("/" + authMode, {
            method: "POST",
            credentials: "same-origin",
            body: JSON.stringify({ username, password }),
        });
        if (!response.ok) {
            const text = await response.text();
            authError.textContent = text || "Ошибка";
            authError.style.display = "block";
            return;
        }
        startChat(username);
    } catch (err) {
        authError.textContent = "Не удалось связаться с сервером";
        authError.style.display = "block";
    }
});

const avatarColors = ["#e17076", "#faa774", "#a695e7", "#7bc862", "#6ec9cb", "#65aadd", "#ee7aae"];
const nameColors = ["#d1585f", "#d08a34", "#8466d6", "#4fae4e", "#2ea6a8", "#3390ec", "#d4589b"];

function colorIndex(name) {
    let hash = 0;
    for (const ch of name) {
        hash = (hash * 31 + ch.codePointAt(0)) | 0;
    }
    return Math.abs(hash) % avatarColors.length;
}

function fillAvatar(el, name) {
    const i = colorIndex(name);
    el.textContent = Array.from(name)[0] || "?";
    el.style.background = "linear-gradient(135deg, " + avatarColors[i] + "cc, " + avatarColors[i] + ")";
}

const monthNames = ["января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"];
const weekdayNames = ["вс", "пн", "вт", "ср", "чт", "пт", "сб"];

function pad2(n) {
    return String(n).padStart(2, "0");
}

function formatTime(date) {
    return pad2(date.getHours()) + ":" + pad2(date.getMinutes());
}

function sameDay(a, b) {
    return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

function formatDay(date) {
    const today = new Date();
    const yesterday = new Date();
    yesterday.setDate(today.getDate() - 1);
    if (sameDay(date, today)) {
        return "Сегодня";
    }
    if (sameDay(date, yesterday)) {
        return "Вчера";
    }
    const day = date.getDate() + " " + monthNames[date.getMonth()];
    return date.getFullYear() === today.getFullYear() ? day : day + " " + date.getFullYear();
}

function formatListTime(date) {
    const now = new Date();
    if (sameDay(date, now)) {
        return formatTime(date);
    }
    const weekAgo = new Date();
    weekAgo.setDate(now.getDate() - 6);
    weekAgo.setHours(0, 0, 0, 0);
    if (date >= weekAgo) {
        return weekdayNames[date.getDay()];
    }
    return pad2(date.getDate()) + "." + pad2(date.getMonth() + 1) + "." + String(date.getFullYear()).slice(2);
}

function formatCreated(date) {
    return date.getDate() + " " + monthNames[date.getMonth()] + " " + date.getFullYear();
}

let demoMode = false;

document.getElementById("demo-login").addEventListener("click", () => {
    authMode = "login";
    authTabs.forEach((t) => t.classList.toggle("active", t.dataset.mode === "login"));
    authSubmit.textContent = "Войти";
    authUsername.value = "demo";
    authPassword.value = "demo";
    authSubmit.click();
});

function startChat(myNickname) {
    authScreen.classList.remove("visible");
    chatScreen.style.display = "flex";
    document.getElementById("demo-chip").classList.toggle("visible", demoMode);

    const logoutTo = (path) => async () => {
        try {
            await fetch(path, { method: "POST", credentials: "same-origin" });
        } finally {
            location.reload();
        }
    };
    document.getElementById("logout").addEventListener("click", logoutTo("/logout"));
    document.getElementById("logout-all").addEventListener("click", logoutTo("/logout/all"));

    const roomList = document.getElementById("room-list");
    const roomSearch = document.getElementById("room-search");
    const roomCreate = document.getElementById("room-create");
    const roomCreateInput = document.getElementById("room-create-input");
    const menu = document.getElementById("menu");
    const menuButton = document.getElementById("menu-button");
    const messages = document.getElementById("messages");
    const emptyState = document.getElementById("empty-state");
    const input = document.getElementById("input");
    const sendButton = document.getElementById("send-button");
    const composer = document.getElementById("composer");
    const replyPreview = document.getElementById("reply-preview");
    const replyPreviewName = document.getElementById("reply-preview-name");
    const replyPreviewText = document.getElementById("reply-preview-text");
    const replyPreviewCancel = document.getElementById("reply-preview-cancel");
    const chatHeader = document.getElementById("chat-header");
    const chatHeaderAvatar = document.getElementById("chat-header-avatar");
    const chatHeaderTitle = document.getElementById("chat-header-title");
    const chatHeaderSubtitle = document.getElementById("chat-header-subtitle");
    const sidebar = document.getElementById("sidebar");
    const sidebarResizer = document.getElementById("sidebar-resizer");

    document.getElementById("menu-user").textContent = myNickname;

    menuButton.addEventListener("click", (event) => {
        event.stopPropagation();
        menu.classList.toggle("open");
    });
    document.addEventListener("click", (event) => {
        if (!menu.contains(event.target)) {
            menu.classList.remove("open");
        }
    });

    document.getElementById("menu-create").addEventListener("click", () => {
        menu.classList.remove("open");
        roomCreate.classList.add("open");
        roomCreateInput.focus();
    });

    let resizingSidebar = false;
    sidebarResizer.addEventListener("mousedown", () => {
        resizingSidebar = true;
        sidebarResizer.classList.add("dragging");
        document.body.style.userSelect = "none";
    });
    document.addEventListener("mousemove", (event) => {
        if (!resizingSidebar) {
            return;
        }
        const width = Math.min(Math.max(event.clientX, 240), 520);
        sidebar.style.width = width + "px";
    });
    document.addEventListener("mouseup", () => {
        if (!resizingSidebar) {
            return;
        }
        resizingSidebar = false;
        sidebarResizer.classList.remove("dragging");
        document.body.style.userSelect = "";
    });

    let socket = null;
    let currentRoom = null;
    let messagesById = new Map(); // для резолва цитаты по id, только среди уже отрисованных в текущей комнате
    let replyingTo = null; // { id, nickname, text } или null
    let drafts = new Map(); // недописанный текст в input, отдельно на каждую комнату
    let latestRooms = {};
    let lastDayKey = null;

    function roomInfo(name) {
        return latestRooms[name] || {};
    }

    function isDirect(name) {
        return roomInfo(name).kind === "direct";
    }

    function displayName(name) {
        const info = roomInfo(name);
        return info.kind === "direct" && info.peer ? info.peer : name;
    }

    function roomParticipants(name) {
        return roomInfo(name).participants || [];
    }

    function roomMembers(name) {
        const info = latestRooms[name];
        return (info && info.members) || [];
    }
    let lastMessageEl = null;
    let lastSender = null;
    let lastReadId = 0;
    let unreadDivider = null;
    let initialLoading = false;
    let initialScrollTimer = null;

    function finishInitialLoad() {
        initialLoading = false;
        if (unreadDivider) {
            unreadDivider.scrollIntoView({ block: "start" });
        } else {
            messages.scrollTop = messages.scrollHeight;
        }
    }

    function scheduleInitialScroll() {
        clearTimeout(initialScrollTimer);
        initialScrollTimer = setTimeout(finishInitialLoad, 150);
    }

    function updateSendButton() {
        sendButton.disabled = input.value.trim() === "";
    }

    function setReplyingTo(msg) {
        replyingTo = msg;
        if (msg) {
            replyPreviewName.textContent = msg.nickname;
            replyPreviewText.textContent = msg.text;
            replyPreview.classList.add("active");
            input.focus();
        } else {
            replyPreview.classList.remove("active");
        }
    }

    replyPreviewCancel.addEventListener("click", () => setReplyingTo(null));

    function isNearBottom() {
        return messages.scrollHeight - messages.scrollTop - messages.clientHeight < 120;
    }

    function scrollToMessage(id) {
        const target = messagesById.get(id);
        if (!target) {
            return;
        }
        target.el.scrollIntoView({ behavior: "smooth", block: "center" });
        target.el.classList.remove("highlight");
        void target.el.offsetWidth;
        target.el.classList.add("highlight");
    }

    function renderMessage(data) {
        const stickToBottom = isNearBottom() || data.nickname === myNickname;
        const own = data.nickname === myNickname;
        const sentAt = data.created_at ? new Date(data.created_at) : null;

        if (sentAt) {
            const dayKey = sentAt.toDateString();
            if (dayKey !== lastDayKey) {
                const dateDivider = document.createElement("div");
                dateDivider.classList.add("date-divider");
                const label = document.createElement("span");
                label.textContent = formatDay(sentAt);
                dateDivider.appendChild(label);
                messages.appendChild(dateDivider);
                lastDayKey = dayKey;
                lastSender = null;
            }
        }

        if (!unreadDivider && !own && lastReadId > 0 && data.id > lastReadId) {
            unreadDivider = document.createElement("div");
            unreadDivider.classList.add("unread-divider");
            unreadDivider.textContent = "Непрочитанные сообщения";
            messages.appendChild(unreadDivider);
            lastSender = null;
        }

        const grouped = lastSender === data.nickname;

        const line = document.createElement("div");
        line.classList.add("message", own ? "own" : "other", "last");
        if (grouped) {
            line.classList.add("grouped");
            lastMessageEl.classList.remove("last");
        }

        const bubble = document.createElement("div");
        bubble.classList.add("bubble");

        if (!own && !grouped) {
            const name = document.createElement("div");
            name.classList.add("bubble-name");
            name.textContent = data.nickname;
            name.style.color = nameColors[colorIndex(data.nickname)];
            bubble.appendChild(name);
        }

        if (data.reply_to) {
            const quoted = messagesById.get(data.reply_to);
            const quote = document.createElement("div");
            quote.classList.add("quote");
            const quoteName = document.createElement("div");
            quoteName.classList.add("quote-name");
            quoteName.textContent = quoted ? quoted.nickname : "Сообщение";
            const quoteText = document.createElement("div");
            quoteText.classList.add("quote-text");
            quoteText.textContent = quoted ? quoted.text : "недоступно";
            quote.appendChild(quoteName);
            quote.appendChild(quoteText);
            quote.addEventListener("click", () => scrollToMessage(data.reply_to));
            bubble.appendChild(quote);
        }

        const text = document.createElement("div");
        text.classList.add("bubble-text");
        text.textContent = data.text;
        if (sentAt) {
            const time = document.createElement("span");
            time.classList.add("bubble-time");
            time.textContent = formatTime(sentAt);
            text.appendChild(time);
        }
        bubble.appendChild(text);

        const replyTarget = { id: data.id, nickname: data.nickname, text: data.text };
        bubble.addEventListener("dblclick", () => setReplyingTo(replyTarget));

        const replyBtn = document.createElement("button");
        replyBtn.classList.add("reply-btn");
        replyBtn.textContent = "↩";
        replyBtn.setAttribute("aria-label", "Ответить");
        replyBtn.addEventListener("click", () => setReplyingTo(replyTarget));

        line.appendChild(bubble);
        line.appendChild(replyBtn);
        messages.appendChild(line);

        messagesById.set(data.id, { nickname: data.nickname, text: data.text, el: line });
        lastMessageEl = line;
        lastSender = data.nickname;

        if (initialLoading) {
            scheduleInitialScroll();
        } else if (stickToBottom) {
            messages.scrollTop = messages.scrollHeight;
        }
    }

    const typingTimers = new Map(); // ник -> id таймера, скрывающего его из индикатора

    function updateHeader() {
        if (currentRoom === null) {
            chatHeader.classList.remove("visible");
            return;
        }
        chatHeader.classList.add("visible");
        chatHeaderTitle.textContent = displayName(currentRoom);
        fillAvatar(chatHeaderAvatar, displayName(currentRoom));

        const names = Array.from(typingTimers.keys());
        if (names.length > 0) {
            chatHeaderSubtitle.textContent = names.join(", ") + (names.length === 1 ? " печатает…" : " печатают…");
            chatHeaderSubtitle.classList.add("active");
            return;
        }
        chatHeaderSubtitle.textContent = headerSubtitle(currentRoom);
        chatHeaderSubtitle.classList.remove("active");
    }

    function headerSubtitle(name) {
        const online = roomMembers(name);
        if (isDirect(name)) {
            return online.includes(displayName(name)) ? "в сети" : "не в сети";
        }
        const total = roomParticipants(name).length;
        return participantsText(total) + ", " + online.length + " в сети";
    }

    function participantsText(n) {
        const mod10 = n % 10;
        const mod100 = n % 100;
        if (mod10 === 1 && mod100 !== 11) {
            return n + " участник";
        }
        if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) {
            return n + " участника";
        }
        return n + " участников";
    }

    function leaveCurrentRoom() {
        if (socket) {
            socket.onclose = null;
            socket.onmessage = null;
            socket.close();
            socket = null;
        }
        currentRoom = null;
        messages.innerHTML = "";
        messages.appendChild(emptyState);
        composer.classList.remove("visible");
        closeRoomPopup();
        updateHeader();
        highlightActiveRoom();
    }

    function handleTypingSignal(data) {
        if (data.nickname === myNickname) {
            return;
        }
        if (typingTimers.has(data.nickname)) {
            clearTimeout(typingTimers.get(data.nickname));
        }
        const timer = setTimeout(() => {
            typingTimers.delete(data.nickname);
            updateHeader();
        }, 3000);
        typingTimers.set(data.nickname, timer);
        updateHeader();
    }

    function clearTypingIndicator() {
        typingTimers.forEach((timer) => clearTimeout(timer));
        typingTimers.clear();
    }

    let lastTypingSentAt = 0;
    input.addEventListener("input", () => {
        updateSendButton();
        if (!socket || input.value === "") {
            return;
        }
        const now = Date.now();
        if (now - lastTypingSentAt < 2000) {
            return;
        }
        lastTypingSentAt = now;
        socket.send(JSON.stringify({ type: "typing" }));
    });

    function connectToRoom(room) {
        if (room === currentRoom) {
            return;
        }
        if (socket) {
            socket.onclose = null; // не реагируем на закрытие, которое сами же и инициировали
            socket.onmessage = null; // старое соединение не должно рисовать в уже переключённый чат
            socket.close();
        }
        if (currentRoom !== null) {
            drafts.set(currentRoom, input.value);
        }
        currentRoom = room;
        messages.innerHTML = "";
        messagesById = new Map();
        lastMessageEl = null;
        lastSender = null;
        lastReadId = 0;
        lastDayKey = null;
        unreadDivider = null;
        initialLoading = true;
        scheduleInitialScroll();
        setReplyingTo(null);
        clearTypingIndicator();
        highlightActiveRoom();
        updateHeader();
        composer.classList.add("visible");
        input.value = drafts.get(room) || "";
        updateSendButton();

        const wsProtocol = location.protocol === "https:" ? "wss://" : "ws://";
        socket = new WebSocket(wsProtocol + location.host + "/ws?room=" + encodeURIComponent(room));
        socket.onopen = () => refreshRooms(); // не ждать следующего тика опроса — обновить count сразу
        socket.onmessage = (event) => {
            const data = JSON.parse(event.data);
            if (data.type === "typing") {
                handleTypingSignal(data);
            } else if (data.type === "read_marker") {
                lastReadId = data.last_read_id;
            } else {
                renderMessage(data);
            }
        };
        input.focus();
    }

    function highlightActiveRoom() {
        roomList.querySelectorAll(".room-item").forEach((el) => {
            el.classList.toggle("active", el.dataset.room === currentRoom);
        });
    }

    function renderRooms() {
        const query = roomSearch.value.trim().toLowerCase();
        const lastId = (name) => {
            const msg = latestRooms[name].last_message;
            return msg ? msg.id : 0;
        };
        const names = Object.keys(latestRooms)
            .filter((name) => displayName(name).toLowerCase().includes(query))
            .sort((a, b) => lastId(b) - lastId(a) || displayName(a).localeCompare(displayName(b)));
        roomList.innerHTML = "";

        if (names.length === 0 && !query) {
            const empty = document.createElement("div");
            empty.classList.add("room-empty");
            empty.textContent = "Чатов пока нет";
            roomList.appendChild(empty);
        }

        names.forEach((name) => {
            const last = latestRooms[name].last_message;

            const item = document.createElement("div");
            item.classList.add("room-item");
            item.dataset.room = name;

            const avatar = document.createElement("div");
            avatar.classList.add("avatar");
            fillAvatar(avatar, displayName(name));

            const info = document.createElement("div");
            info.classList.add("room-info");
            const top = document.createElement("div");
            top.classList.add("room-top");
            const title = document.createElement("div");
            title.classList.add("room-name");
            title.textContent = displayName(name);
            top.appendChild(title);
            if (last) {
                const time = document.createElement("div");
                time.classList.add("room-time");
                time.textContent = formatListTime(new Date(last.created_at));
                top.appendChild(time);
            }
            const sub = document.createElement("div");
            sub.classList.add("room-sub");
            if (last) {
                if (last.nickname === myNickname || !isDirect(name)) {
                    const author = document.createElement("span");
                    author.classList.add("room-sub-author");
                    author.textContent = (last.nickname === myNickname ? "Вы" : last.nickname) + ": ";
                    sub.appendChild(author);
                }
                sub.appendChild(document.createTextNode(last.text));
            } else {
                sub.textContent = "Нет сообщений";
            }
            const bottom = document.createElement("div");
            bottom.classList.add("room-bottom");
            bottom.appendChild(sub);
            const unread = name === currentRoom ? 0 : latestRooms[name].unread || 0;
            if (unread > 0) {
                const count = document.createElement("div");
                count.classList.add("room-count", "online");
                count.textContent = unread;
                bottom.appendChild(count);
            }
            info.appendChild(top);
            info.appendChild(bottom);

            item.appendChild(avatar);
            item.appendChild(info);

            item.addEventListener("click", () => connectToRoom(name));
            roomList.appendChild(item);
        });
        highlightActiveRoom();
        renderPeople(query);
    }

    let peopleResults = [];
    let peopleTimer = null;

    function renderPeople(query) {
        if (!query) {
            return;
        }
        const peers = new Set(Object.keys(latestRooms).filter(isDirect).map(displayName));
        const people = peopleResults.filter((user) => !peers.has(user));
        if (people.length === 0) {
            if (roomList.children.length === 0) {
                const empty = document.createElement("div");
                empty.classList.add("room-empty");
                empty.textContent = "Ничего не найдено";
                roomList.appendChild(empty);
            }
            return;
        }
        const header = document.createElement("div");
        header.classList.add("list-section");
        header.textContent = "Люди";
        roomList.appendChild(header);
        people.forEach((user) => {
            const item = document.createElement("div");
            item.classList.add("room-item");
            const avatar = document.createElement("div");
            avatar.classList.add("avatar");
            fillAvatar(avatar, user);
            const info = document.createElement("div");
            info.classList.add("room-info");
            const title = document.createElement("div");
            title.classList.add("room-name");
            title.textContent = user;
            const sub = document.createElement("div");
            sub.classList.add("room-sub");
            sub.textContent = "Написать сообщение";
            info.appendChild(title);
            info.appendChild(sub);
            item.appendChild(avatar);
            item.appendChild(info);
            item.addEventListener("click", () => openDirect(user));
            roomList.appendChild(item);
        });
    }

    async function searchUsers(query) {
        try {
            const response = await fetch("/users?q=" + encodeURIComponent(query), { credentials: "same-origin" });
            if (!response.ok) {
                return [];
            }
            return await response.json();
        } catch (err) {
            return [];
        }
    }

    roomSearch.addEventListener("input", () => {
        renderRooms();
        const query = roomSearch.value.trim();
        clearTimeout(peopleTimer);
        if (!query) {
            peopleResults = [];
            return;
        }
        peopleTimer = setTimeout(async () => {
            const found = await searchUsers(query);
            if (roomSearch.value.trim() !== query) {
                return;
            }
            peopleResults = found;
            renderRooms();
        }, 250);
    });

    async function openDirect(user) {
        try {
            const response = await fetch("/direct", {
                method: "POST",
                credentials: "same-origin",
                body: JSON.stringify({ username: user }),
            });
            if (!response.ok) {
                return;
            }
            const data = await response.json();
            roomSearch.value = "";
            peopleResults = [];
            await refreshRooms();
            connectToRoom(data.name);
        } catch (err) {
            return;
        }
    }

    const roomPopup = document.getElementById("room-popup");
    const roomPopupAvatar = document.getElementById("room-popup-avatar");
    const roomPopupTitle = document.getElementById("room-popup-title");
    const roomPopupCreated = document.getElementById("room-popup-created");
    const roomPopupMembersTitle = document.getElementById("room-popup-members-title");
    const roomPopupMembers = document.getElementById("room-popup-members");
    const roomPopupAdd = document.getElementById("room-popup-add");
    const roomPopupAddInput = document.getElementById("room-popup-add-input");
    const roomPopupAddResults = document.getElementById("room-popup-add-results");
    const roomPopupActions = document.getElementById("room-popup-actions");
    const roomPopupAddButton = document.getElementById("room-popup-add-button");
    const roomPopupLeave = document.getElementById("room-popup-leave");

    function fillRoomPopup() {
        const info = roomInfo(currentRoom);
        const direct = isDirect(currentRoom);
        fillAvatar(roomPopupAvatar, displayName(currentRoom));
        roomPopupTitle.textContent = displayName(currentRoom);
        roomPopupActions.style.display = direct ? "none" : "";
        if (direct) {
            roomPopupCreated.textContent = headerSubtitle(currentRoom);
            roomPopupMembersTitle.textContent = "";
            roomPopupMembers.innerHTML = "";
            roomPopupAdd.classList.remove("open");
            return;
        }
        roomPopupCreated.textContent = info.created_at ? "Создана " + formatCreated(new Date(info.created_at)) : "";
        const online = new Set(roomMembers(currentRoom));
        const participants = roomParticipants(currentRoom);
        roomPopupMembersTitle.textContent = participantsText(participants.length);
        roomPopupMembers.innerHTML = "";
        participants.forEach((member) => {
            const row = document.createElement("div");
            row.classList.add("popup-member");
            const avatar = document.createElement("div");
            avatar.classList.add("avatar");
            fillAvatar(avatar, member);
            const text = document.createElement("div");
            const name = document.createElement("div");
            name.textContent = member === myNickname ? member + " (вы)" : member;
            const status = document.createElement("div");
            status.classList.add("popup-member-status");
            if (online.has(member)) {
                status.classList.add("online");
                status.textContent = "в сети";
            } else {
                status.textContent = "не в сети";
            }
            text.appendChild(name);
            text.appendChild(status);
            row.appendChild(avatar);
            row.appendChild(text);
            roomPopupMembers.appendChild(row);
        });
    }

    function openRoomPopup() {
        if (currentRoom === null) {
            return;
        }
        roomPopupAdd.classList.remove("open");
        roomPopupAddInput.value = "";
        roomPopupAddResults.innerHTML = "";
        fillRoomPopup();
        roomPopup.classList.add("open");
    }

    function closeRoomPopup() {
        roomPopup.classList.remove("open");
    }

    roomPopupAddButton.addEventListener("click", () => {
        roomPopupAdd.classList.toggle("open");
        roomPopupAddInput.value = "";
        roomPopupAddResults.innerHTML = "";
        roomPopupAddInput.focus();
    });

    let addTimer = null;
    roomPopupAddInput.addEventListener("input", () => {
        clearTimeout(addTimer);
        const query = roomPopupAddInput.value.trim();
        if (!query) {
            roomPopupAddResults.innerHTML = "";
            return;
        }
        addTimer = setTimeout(async () => {
            const found = await searchUsers(query);
            if (roomPopupAddInput.value.trim() !== query) {
                return;
            }
            const already = new Set(roomParticipants(currentRoom));
            roomPopupAddResults.innerHTML = "";
            const candidates = found.filter((user) => !already.has(user));
            if (candidates.length === 0) {
                const empty = document.createElement("div");
                empty.classList.add("popup-hint");
                empty.textContent = found.length ? "Все уже в группе" : "Никого не найдено";
                roomPopupAddResults.appendChild(empty);
                return;
            }
            candidates.forEach((user) => {
                const row = document.createElement("div");
                row.classList.add("popup-member", "clickable");
                const avatar = document.createElement("div");
                avatar.classList.add("avatar");
                fillAvatar(avatar, user);
                const name = document.createElement("div");
                name.textContent = user;
                row.appendChild(avatar);
                row.appendChild(name);
                row.addEventListener("click", () => addMember(user));
                roomPopupAddResults.appendChild(row);
            });
        }, 250);
    });

    async function addMember(user) {
        try {
            const response = await fetch("/rooms/" + encodeURIComponent(currentRoom) + "/members", {
                method: "POST",
                credentials: "same-origin",
                body: JSON.stringify({ username: user }),
            });
            if (!response.ok) {
                return;
            }
        } catch (err) {
            return;
        }
        roomPopupAdd.classList.remove("open");
        roomPopupAddInput.value = "";
        roomPopupAddResults.innerHTML = "";
        await refreshRooms();
    }

    roomPopupLeave.addEventListener("click", async () => {
        if (!confirm("Выйти из группы «" + currentRoom + "»?")) {
            return;
        }
        try {
            const response = await fetch("/rooms/" + encodeURIComponent(currentRoom) + "/leave", {
                method: "POST",
                credentials: "same-origin",
            });
            if (!response.ok) {
                return;
            }
        } catch (err) {
            return;
        }
        leaveCurrentRoom();
        refreshRooms();
    });

    chatHeader.addEventListener("click", openRoomPopup);
    document.getElementById("room-popup-close").addEventListener("click", closeRoomPopup);
    roomPopup.addEventListener("click", (event) => {
        if (event.target === roomPopup) {
            closeRoomPopup();
        }
    });
    document.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
            closeRoomPopup();
        }
    });

    async function refreshRooms() {
        try {
            const response = await fetch("/rooms", { credentials: "same-origin" });
            if (response.status === 401) {
                location.reload();
                return;
            }
            if (!response.ok) {
                return;
            }
            latestRooms = await response.json();
            if (currentRoom !== null && !latestRooms[currentRoom]) {
                leaveCurrentRoom();
            }
            renderRooms();
            updateHeader();
            if (roomPopup.classList.contains("open")) {
                fillRoomPopup();
            }
        } catch (err) {
            // тихо игнорируем — следующий тик обновит
        }
    }

    const roomCreateError = document.getElementById("room-create-error");

    async function createRoom(name) {
        roomCreateError.textContent = "";
        try {
            const response = await fetch("/rooms", {
                method: "POST",
                credentials: "same-origin",
                body: JSON.stringify({ name }),
            });
            if (response.status === 409) {
                roomCreateError.textContent = "Такое название уже занято";
                return;
            }
            if (!response.ok) {
                roomCreateError.textContent = "Не удалось создать группу";
                return;
            }
        } catch (err) {
            roomCreateError.textContent = "Не удалось связаться с сервером";
            return;
        }
        roomCreateInput.value = "";
        roomCreate.classList.remove("open");
        connectToRoom(name);
        refreshRooms(); // не ждать следующего тика опроса, обновить сайдбар сразу
    }

    roomCreateInput.addEventListener("keydown", (event) => {
        if (event.key === "Escape") {
            roomCreateInput.value = "";
            roomCreate.classList.remove("open");
            return;
        }
        if (event.key === "Enter" && roomCreateInput.value.trim() !== "") {
            createRoom(roomCreateInput.value.trim());
        }
    });

    function sendMessage() {
        const text = input.value.trim();
        if (text === "" || !socket) {
            return;
        }
        const payload = { text };
        if (replyingTo) {
            payload.reply_to = replyingTo.id;
        }
        socket.send(JSON.stringify(payload));
        input.value = "";
        updateSendButton();
        setReplyingTo(null);
    }

    input.addEventListener("keydown", (event) => {
        if (event.key === "Enter") {
            sendMessage();
        } else if (event.key === "Escape") {
            setReplyingTo(null);
        }
    });
    sendButton.addEventListener("click", sendMessage);

    messages.appendChild(emptyState);
    updateSendButton();
    refreshRooms();
    setInterval(refreshRooms, 1500);
}

// при загрузке страницы — проверить, нет ли уже валидной сессии (cookie),
// чтобы не заставлять логиниться заново после обновления страницы.
// Пока идёт проверка, оба экрана скрыты (см. #auth-screen в CSS) —
// чтобы не мелькал экран входа перед тем, как окажется, что мы уже залогинены.
(async () => {
    try {
        const config = await fetch("/config");
        if (config.ok) {
            demoMode = (await config.json()).demo === true;
        }
    } catch (err) {
        demoMode = false;
    }
    document.getElementById("demo-banner").classList.toggle("visible", demoMode);
    try {
        const response = await fetch("/me", { credentials: "same-origin" });
        if (response.ok) {
            const data = await response.json();
            startChat(data.username);
            return;
        }
    } catch (err) {
        // сервер недоступен — тоже считаем, что не залогинены
    }
    authScreen.classList.add("visible");
})();

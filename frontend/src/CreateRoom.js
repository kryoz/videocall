import React, { useEffect, useState, useRef } from "react";
import { Card, Button, Form, Container, Alert, InputGroup, Modal } from "react-bootstrap";
import {useLocation, useNavigate} from "react-router-dom";
import { useAuth } from "./contexts/AuthContext.js";
import { inviteUserToRoom } from "./services/pushNotifications";
import { useAuthFetch } from "./hooks/useAuthFetch";
import { useBackButtonHandler } from './hooks/useBackButtonHandler';
import {pwaInstall} from './services/PwaInstall';

const BASE_PATH = process.env.REACT_APP_BASE_PATH || "";

export default function CreateRoom() {
    const { username, userId, jwt, setAuth } = useAuth();
    const [shareLink, setShareLink] = useState(null);
    const [joinLink, setJoinLink] = useState(null);
    const [roomId, setRoomId] = useState(null);
    const [copied, setCopied] = useState(false);
    const navigate = useNavigate();
    const location = useLocation();
    const [error, setError] = useState("");
    const authFetch = useAuthFetch();
    const { canInstallPWA, installPWA } = pwaInstall();

    // Invite modal state
    const [showInviteModal, setShowInviteModal] = useState(false);
    const [inviteUsername, setInviteUsername] = useState("");
    const [inviteLoading, setInviteLoading] = useState(false);
    const [inviteError, setInviteError] = useState("");
    const [recentContacts, setRecentContacts] = useState([]);
    const [loadingRecent, setLoadingRecent] = useState(false);
    const inviteInputRef = useRef(null);

    const fadeError = (msg) => {
        setError(msg);
        setTimeout(() => setError(null), 3000);
    };

    // Redirect to auth if no user
    useEffect(() => {
        if (!userId || !username) {
            goToAuth('/auth');
        }
    }, [userId, username, navigate]);

    useBackButtonHandler({
        isExitPage: true,
        confirmMessage: 'Хотите закрыть приложение?'
    });

    // Автофокус на поле с вводом ника для приглашения
    useEffect(() => {
        if (showInviteModal && inviteInputRef.current) {
            setTimeout(() => {
                inviteInputRef.current?.focus();
            }, 100);
        }
    }, [showInviteModal]);

    // Fetch recent contacts when modal opens
    useEffect(() => {
        const fetchRecentContacts = async () => {
            if (!showInviteModal || !jwt) {
                setRecentContacts([]);
                return;
            }

            setLoadingRecent(true);
            try {
                const response = await authFetch(`${BASE_PATH}/api/contacts?page=1&page_size=5`);
                if (response.ok) {
                    const data = await response.json();
                    setRecentContacts(data.contacts || []);
                }
            } catch (err) {
                console.error("Error fetching recent contacts:", err);
                setRecentContacts([]);
            } finally {
                setLoadingRecent(false);
            }
        };

        fetchRecentContacts();
    }, [showInviteModal, jwt, authFetch]);

    async function createRoom(ev) {
        ev.preventDefault();

        if (!jwt) {
            fadeError("Требуется авторизация");
            goToAuth();
            return;
        }

        const res = await authFetch(`${BASE_PATH}/api/rooms`, {
            method: "POST",
        });

        if (!res.ok) {
            fadeError("Ошибка создания комнаты. Что-то на сервере.");
            return;
        }

        const data = await res.json();
        setShareLink(BASE_PATH + data.join_url);
        setJoinLink(`/room/${data.room_id}`);
        setRoomId(data.room_id);
        setAuth(data.jwt, userId, username);
    }

    const copyToClipboard = async () => {
        if (!shareLink) return;

        if (navigator.share) {
            try {
                await navigator.share({
                    title: document.title,
                    text: 'Приглашаю на видеозвонок '+window.location.origin + shareLink,
                })
            } catch (err) {
                console.error("Copy error:", err);
            }
        } else {
            await navigator.clipboard.writeText(window.location.origin + shareLink);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        }
    };

    const handleInvite = async () => {
        if (!inviteUsername || !roomId || !jwt) return;

        setInviteLoading(true);
        setInviteError("");

        try {
            await inviteUserToRoom(jwt, roomId, inviteUsername);
            setShowInviteModal(false);
            setInviteUsername("");
            fadeError("Приглашение отправлено! Можно заходить в комнату.");
        } catch (err) {
            setInviteError(err.message);
        } finally {
            setInviteLoading(false);
        }
    };

    const goToAuth = () => {
        navigate('/auth', {
            replace: true,
            state: { from: location.pathname + location.search }
        });
    };

    const gotoJoin = () => {
        if (!joinLink) return;
        navigate(joinLink, {replace: true});
    };

    return (
        <Container className="py-5" style={{ maxWidth: 480 }}>
            <div className="d-flex justify-content-between align-items-center mb-4">
                <h2>Video Calls</h2>
                <div className="d-flex align-items-center gap-2">
                    {!jwt && (
                        <Button variant="outline-secondary" size="sm" onClick={goToAuth}>
                            Войти
                        </Button>
                    )}
                    <span className="text-muted small">
                        {username} {!jwt && "(Guest)"}
                    </span>
                </div>
            </div>

            <Card className="p-4">
                {!shareLink && (
                    <Form className="d-grid gap-2">
                        {error && <Alert variant="danger">{error}</Alert>}
                        {jwt && (
                            <Button variant="light" size="w-100" onClick={() => navigate('/contacts')}>
                                Позвонить
                            </Button>
                        )}
                        <Button variant="secondary" size="w-100" onClick={createRoom}>
                            Пригласить
                        </Button>
                        {canInstallPWA && (
                            <Button variant="info" size="w-100" onClick={installPWA}>
                                Установить приложение
                            </Button>
                        )}
                    </Form>
                )}
                {shareLink && (
                    <Alert variant="primary" className="mt-4">
                        <h5>Приглашение по ссылке</h5>
                        <Form.Label className="mt-2 mb-1">Нажмите поделиться ссылкой или самостоятельно отправьте собеседнику:</Form.Label>

                        <InputGroup>
                            <Form.Control readOnly value={window.location.origin + shareLink} />
                            <Button
                                variant={copied ? "outline-success" : "secondary"}
                                onClick={copyToClipboard}
                            >
                                {copied ? "✓ Скопировано" : "1. Поделиться"}
                            </Button>
                            <Button onClick={gotoJoin} variant="outline-secondary">
                                2. Начать звонок
                            </Button>
                        </InputGroup>

                        {jwt && (
                            <Button
                                variant="outline-primary"
                                className="w-100 mt-3"
                                onClick={() => setShowInviteModal(true)}
                            >
                                Недавние звонки
                            </Button>
                        )}
                    </Alert>
                )}
            </Card>

            <Modal show={showInviteModal} onHide={() => setShowInviteModal(false)}>
                <Modal.Header closeButton>
                    <Modal.Title>Пригласить пользователя</Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    {inviteError && <Alert variant="danger">{inviteError}</Alert>}
                    <Form.Group>
                        <Form.Label>Кого пригласить?</Form.Label>
                        <Form.Control
                            ref={inviteInputRef}
                            value={inviteUsername}
                            onChange={(e) => setInviteUsername(e.target.value)}
                            placeholder="Введите имя пользователя"
                        />
                    </Form.Group>
                    
                    {recentContacts.length > 0 && (
                        <div className="mt-3">
                            <Form.Label>Недавние контакты:</Form.Label>
                            {loadingRecent ? (
                                <div className="d-flex justify-content-center py-2">
                                    <Spinner size="sm" animation="border" variant="primary" />
                                </div>
                            ) : (
                                <div className="d-flex flex-wrap gap-2">
                                    {recentContacts.map((contact, index) => (
                                        <Button
                                            key={index}
                                            variant="outline-secondary"
                                            size="sm"
                                            onClick={() => {
                                                setInviteUsername(contact.ContactName);
                                                inviteInputRef.current?.focus();
                                            }}
                                        >
                                            {contact.ContactName}
                                        </Button>
                                    ))}
                                </div>
                            )}
                        </div>
                    )}
                </Modal.Body>
                <Modal.Footer>
                    <Button
                        variant="secondary"
                        onClick={handleInvite}
                        disabled={inviteLoading || !inviteUsername}
                    >
                        {inviteLoading ? "Отправляем..." : "Отправить приглашение"}
                    </Button>
                    <Button variant="primary" onClick={() => setShowInviteModal(false)}>
                        Отмена
                    </Button>
                </Modal.Footer>
            </Modal>
        </Container>
    );
}
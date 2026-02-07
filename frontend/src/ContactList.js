import React, { useState, useEffect } from "react";
import { Container, Card, Button, Table, Form, Alert, Modal, Spinner } from "react-bootstrap";
import {useLocation, useNavigate} from "react-router-dom";
import { useAuth } from "./contexts/AuthContext";
import { useAuthFetch } from "./hooks/useAuthFetch";
import { useBackButtonHandler } from './hooks/useBackButtonHandler';
import { inviteUserToRoom } from "./services/pushNotifications";

const BASE_PATH = process.env.REACT_APP_BASE_PATH || "";

export default function ContactList() {
    const { username, jwt } = useAuth();
    const [contacts, setContacts] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [totalContacts, setTotalContacts] = useState(0);
    const [showAddModal, setShowAddModal] = useState(false);
    const [addUsername, setAddUsername] = useState("");
    const [addLoading, setAddLoading] = useState(false);
    const [addError, setAddError] = useState("");
    const navigate = useNavigate();
    const location = useLocation();
    const authFetch = useAuthFetch();

    useBackButtonHandler({
        isExitPage: false,
        onBackPress: () => {
            navigate('/');
        }
    });

    const fetchContacts = async (page = 1) => {
        if (!jwt) {
            navigate('/auth', {
                replace: true,
                state: { from: location.pathname + location.search }
            });
            return;
        }

        setLoading(true);
        setError("");

        try {
            const response = await authFetch(`${BASE_PATH}/api/contacts?page=${page}&page_size=10`);
            
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }

            const data = await response.json();
            setContacts(data.contacts || []);
            setTotalPages(Math.ceil(data.total / data.page_size));
            setTotalContacts(data.total);
            setCurrentPage(data.page);
        } catch (err) {
            console.error("Error fetching contacts:", err);
            setError("Ошибка загрузки контактов. Попробуйте позднее.");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchContacts(currentPage);
    }, [currentPage]);

    const handleAddContact = async () => {
        if (!addUsername.trim()) {
            setAddError("Введите имя контакта");
            return;
        }

        setAddLoading(true);
        setAddError("");

        try {
            const response = await authFetch(`${BASE_PATH}/api/contacts`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                },
                body: JSON.stringify({
                    contact_username: addUsername.trim()
                }),
            });

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.error);
            }

            setShowAddModal(false);
            setAddUsername("");
            fetchContacts(currentPage); // Refresh the list
        } catch (err) {
            console.error("Error adding contact:", err);
            setAddError(err.message || "Ошибка при добавлении");
        } finally {
            setAddLoading(false);
        }
    };

    const handleRemoveContact = async (contactId) => {
        if (!window.confirm(`Are you sure you want to remove contact from your contacts?`)) {
            return;
        }

        try {
            const response = await authFetch(`${BASE_PATH}/api/contacts/${contactId}`, {
                method: "DELETE",
            });

            if (!response.ok) {
                throw new Error("Failed to remove contact");
            }

            fetchContacts(currentPage); // Refresh the list
        } catch (err) {
            console.error("Error removing contact:", err);
            setError("Failed to remove contact. Please try again.");
        }
    };

    const handleCallContact = async (contactUsername) => {
        try {
            const roomResponse = await authFetch(`${BASE_PATH}/api/rooms`, {
                method: "POST",
            });

            if (!roomResponse.ok) {
                console.error("Error starting call:", roomResponse.body);
                throw new Error("Ошибка при создании комнаты!");
            }

            const roomData = await roomResponse.json();
            const ok = await inviteUserToRoom(jwt, roomData.room_id, contactUsername)

            if (ok) {
                navigate(`/room/${roomData.room_id}`);
            }
        } catch (err) {
            setError(err.message);
        }
    };

    const formatDate = (dateString) => {
        if (!dateString) return "Never";
        const date = new Date(dateString);
        return date.toLocaleString();
    };

    return (
        <Container className="py-4" style={{ maxWidth: 800 }}>
            <div className="d-flex justify-content-between align-items-center mb-4">
                <h2>Контакты</h2>
                <div className="d-flex align-items-center gap-2">
                    <span className="text-muted small">
                        {username} {!jwt && "(Guest)"}
                    </span>
                </div>
            </div>

            {error && <Alert variant="danger" onClose={() => setError("")} dismissible>{error}</Alert>}

            {loading ? (
                <div className="d-flex justify-content-center py-5">
                    <Spinner animation="border" variant="primary" />
                </div>
            ) : contacts.length === 0 ? (
                <Card className="text-center py-5">
                    <Card.Body>
                        <h5 className="text-muted">Пока нет контактов</h5>
                        <p className="text-muted">Добавьте первый контакт</p>
                        <Button variant="primary" onClick={() => setShowAddModal(true)}>
                            Добавить
                        </Button>
                    </Card.Body>
                </Card>
            ) : (
                <>
                    <Card>
                        <div className="d-flex gap-2 mb-2">
                            <Button variant="primary" size="w-50" onClick={() => setShowAddModal(true)}>
                                Добавить
                            </Button>
                            <Button variant="secondary" size="w-50" onClick={() => navigate('/')}>
                                Назад
                            </Button>
                        </div>
                        <Table striped hover className="mb-0">
                            <thead>
                                <tr>
                                    <th>Имя</th>
                                    <th>Действия</th>
                                    <th>Последний звонок</th>
                                </tr>
                            </thead>
                            <tbody>
                                {contacts.map((contact, index) => (
                                    <tr key={index}>
                                        <td>{contact.ContactName}</td>
                                        <td>
                                            <div className="d-flex align-items-center gap-2">
                                                <Button
                                                    variant="success"
                                                    size="sm"
                                                    className="me-2"
                                                    onClick={() => handleCallContact(contact.ContactName)}
                                                >
                                                    📞
                                                </Button>
                                                <Button
                                                    variant="danger"
                                                    size="sm"
                                                    onClick={() => handleRemoveContact(contact.ContactID)}
                                                >
                                                    ✗
                                                </Button>
                                            </div>
                                        </td>
                                        <td>{formatDate(contact.CalledAt)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </Table>
                    </Card>

                    {/* Pagination */}
                    {totalPages > 1 && (
                        <div className="d-flex justify-content-between align-items-center mt-3">
                            <div className="text-muted">
                                Показаны {((currentPage - 1) * 10) + 1} - {Math.min(currentPage * 10, totalContacts)} из {totalContacts} контактов
                            </div>
                            <div>
                                <Button 
                                    variant="outline-primary" 
                                    disabled={currentPage === 1}
                                    onClick={() => setCurrentPage(currentPage - 1)}
                                >
                                    Пред.
                                </Button>
                                <span className="mx-2 text-muted">
                                    Страница {currentPage} из {totalPages}
                                </span>
                                <Button 
                                    variant="outline-primary" 
                                    disabled={currentPage === totalPages}
                                    onClick={() => setCurrentPage(currentPage + 1)}
                                >
                                    След.
                                </Button>
                            </div>
                        </div>
                    )}
                </>
            )}

            {/* Add Contact Modal */}
            <Modal show={showAddModal} onHide={() => setShowAddModal(false)}>
                <Modal.Header closeButton>
                    <Modal.Title>Добавить контакт</Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    {addError && <Alert variant="danger">{addError}</Alert>}
                    <Form>
                        <Form.Group>
                            <Form.Label>Имя пользователя</Form.Label>
                            <Form.Control
                                type="text"
                                placeholder="Ввидите имя"
                                value={addUsername}
                                onChange={(e) => setAddUsername(e.target.value)}
                                disabled={addLoading}
                            />
                            <Form.Text className="text-muted">
                                Ввидите имя пользователя, которого хотите добавить в контакт-лист
                            </Form.Text>
                        </Form.Group>
                    </Form>
                </Modal.Body>
                <Modal.Footer>
                    <Button
                        variant="secondary"
                        onClick={handleAddContact}
                        disabled={addLoading || !addUsername.trim()}
                    >
                        {addLoading ? "Добавляем..." : "Добавить контакт"}
                    </Button>
                    <Button variant="primary" onClick={() => setShowAddModal(false)}>
                        Отмена
                    </Button>
                </Modal.Footer>
            </Modal>
        </Container>
    );
}
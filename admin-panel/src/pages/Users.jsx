import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import axios from 'axios';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Badge } from '../components/ui/Badge';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '../components/ui/Table';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../components/ui/Dialog';
import { Search, Eye, Coins, Ban, Trash2, UserPlus } from 'lucide-react';

const UsersPage = () => {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [deleteDialog, setDeleteDialog] = useState({ open: false, user: null });
  const [goldDialog, setGoldDialog] = useState({ open: false, user: null, amount: '' });
  const [actionLoading, setActionLoading] = useState(false);
  const navigate = useNavigate();

  useEffect(() => {
    fetchUsers();
  }, []);

  const fetchUsers = async () => {
    try {
      const token = localStorage.getItem('adminToken');
      const response = await axios.get('/api/admin/users', {
        headers: { Authorization: `Bearer ${token}` }
      });
      setUsers(response.data || []);
      setLoading(false);
    } catch (err) {
      console.error('Kullanıcılar yüklenirken hata:', err);
      setLoading(false);
    }
  };

  const handleBan = async (userId, currentStatus) => {
    try {
      await axios.post('/api/admin/users/ban', {
        user_id: userId,
        ban: !currentStatus
      });
      fetchUsers();
    } catch (err) {
      alert('İşlem başarısız');
    }
  };

  const handleAddGold = async () => {
    if (!goldDialog.amount || isNaN(goldDialog.amount)) return;
    
    setActionLoading(true);
    try {
      await axios.post('/api/admin/users/gold', {
        user_id: goldDialog.user.id,
        amount: parseInt(goldDialog.amount)
      });
      setGoldDialog({ open: false, user: null, amount: '' });
      fetchUsers();
    } catch (err) {
      alert('Altın eklenemedi');
    } finally {
      setActionLoading(false);
    }
  };

  const handleDelete = async () => {
    if (!deleteDialog.user) return;
    
    setActionLoading(true);
    try {
      await axios.delete(`/api/admin/users/${deleteDialog.user.id}`);
      setDeleteDialog({ open: false, user: null });
      fetchUsers();
    } catch (err) {
      alert('Kullanıcı silinemedi');
    } finally {
      setActionLoading(false);
    }
  };

  const filteredUsers = users.filter(u =>
    u.username.toLowerCase().includes(search.toLowerCase()) ||
    (u.email && u.email.toLowerCase().includes(search.toLowerCase()))
  );

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-muted-foreground">Yükleniyor...</div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold">Kullanıcılar</h1>
          <p className="text-muted-foreground mt-1">
            {users.length} kullanıcı kayıtlı
          </p>
        </div>
        <div className="relative w-full sm:w-72">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Kullanıcı ara..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="pl-9"
          />
        </div>
      </div>

      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Kullanıcı</TableHead>
                <TableHead>E-posta</TableHead>
                <TableHead>Altın</TableHead>
                <TableHead>Durum</TableHead>
                <TableHead className="text-right">İşlemler</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredUsers.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center py-8 text-muted-foreground">
                    Kullanıcı bulunamadı
                  </TableCell>
                </TableRow>
              ) : (
                filteredUsers.map((user) => (
                  <TableRow key={user.id} className={user.is_banned ? 'opacity-50' : ''}>
                    <TableCell>
                      <div className="flex items-center gap-3">
                        <div className="h-10 w-10 rounded-full bg-primary/10 flex items-center justify-center">
                          <span className="text-sm font-medium text-primary">
                            {user.username.charAt(0).toUpperCase()}
                          </span>
                        </div>
                        <div>
                          <p className="font-medium">{user.username}</p>
                          {user.is_guest && (
                            <Badge variant="secondary" className="text-xs">Misafir</Badge>
                          )}
                        </div>
                      </div>
                    </TableCell>
                    <TableCell className="text-muted-foreground">
                      {user.email || '-'}
                    </TableCell>
                    <TableCell>
                      <span className="font-medium text-yellow-500">{user.gold}</span>
                    </TableCell>
                    <TableCell>
                      {user.is_banned ? (
                        <Badge variant="destructive">Yasaklı</Badge>
                      ) : (
                        <Badge variant="success">Aktif</Badge>
                      )}
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex items-center justify-end gap-2">
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => navigate(`/users/${user.id}`)}
                          title="Detay"
                        >
                          <Eye className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setGoldDialog({ open: true, user, amount: '' })}
                          title="Altın Ekle"
                        >
                          <Coins className="h-4 w-4 text-yellow-500" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => handleBan(user.id, user.is_banned)}
                          title={user.is_banned ? 'Yasağı Kaldır' : 'Yasakla'}
                        >
                          <Ban className={`h-4 w-4 ${user.is_banned ? 'text-green-500' : 'text-destructive'}`} />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => setDeleteDialog({ open: true, user })}
                          title="Sil"
                        >
                          <Trash2 className="h-4 w-4 text-destructive" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* Gold Dialog */}
      <Dialog open={goldDialog.open} onOpenChange={(open) => setGoldDialog({ ...goldDialog, open })}>
        <DialogContent onClose={() => setGoldDialog({ open: false, user: null, amount: '' })}>
          <DialogHeader>
            <DialogTitle>Altın Ekle</DialogTitle>
            <DialogDescription>
              {goldDialog.user?.username} kullanıcısına altın ekle
            </DialogDescription>
          </DialogHeader>
          <div className="py-4">
            <Input
              type="number"
              placeholder="Miktar"
              value={goldDialog.amount}
              onChange={(e) => setGoldDialog({ ...goldDialog, amount: e.target.value })}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setGoldDialog({ open: false, user: null, amount: '' })}>
              İptal
            </Button>
            <Button onClick={handleAddGold} disabled={actionLoading}>
              {actionLoading ? 'Ekleniyor...' : 'Ekle'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Delete Dialog */}
      <Dialog open={deleteDialog.open} onOpenChange={(open) => setDeleteDialog({ ...deleteDialog, open })}>
        <DialogContent onClose={() => setDeleteDialog({ open: false, user: null })}>
          <DialogHeader>
            <DialogTitle>Kullanıcıyı Sil</DialogTitle>
            <DialogDescription>
              Bu işlem geri alınamaz. {deleteDialog.user?.username} kullanıcısı kalıcı olarak silinecek.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteDialog({ open: false, user: null })}>
              İptal
            </Button>
            <Button variant="destructive" onClick={handleDelete} disabled={actionLoading}>
              {actionLoading ? 'Siliniyor...' : 'Sil'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default UsersPage;

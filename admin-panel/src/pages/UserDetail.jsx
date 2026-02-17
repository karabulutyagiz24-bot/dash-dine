import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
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
import { ArrowLeft, Coins, Ban, Trash2, Trophy, Clock, Calendar } from 'lucide-react';

const UserDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [user, setUser] = useState(null);
  const [games, setGames] = useState([]);
  const [loading, setLoading] = useState(true);
  const [goldDialog, setGoldDialog] = useState({ open: false, amount: '' });
  const [actionLoading, setActionLoading] = useState(false);

  useEffect(() => {
    fetchUserDetail();
    fetchUserGames();
  }, [id]);

  const fetchUserDetail = async () => {
    try {
      const response = await axios.get(`/api/admin/users/${id}`);
      setUser(response.data);
      setLoading(false);
    } catch (err) {
      console.error('Kullanıcı detayı yüklenirken hata:', err);
      setLoading(false);
    }
  };

  const fetchUserGames = async () => {
    try {
      const response = await axios.get(`/api/admin/users/${id}/games`);
      setGames(response.data || []);
    } catch (err) {
      console.error('Oyunlar yüklenirken hata:', err);
    }
  };

  const handleAddGold = async () => {
    if (!goldDialog.amount || isNaN(goldDialog.amount)) return;
    
    setActionLoading(true);
    try {
      await axios.post('/api/admin/users/gold', {
        user_id: parseInt(id),
        amount: parseInt(goldDialog.amount)
      });
      setGoldDialog({ open: false, amount: '' });
      fetchUserDetail();
    } catch (err) {
      alert('Altın eklenemedi');
    } finally {
      setActionLoading(false);
    }
  };

  const handleBan = async () => {
    if (!user) return;
    
    setActionLoading(true);
    try {
      await axios.post('/api/admin/users/ban', {
        user_id: parseInt(id),
        ban: !user.user.is_banned
      });
      fetchUserDetail();
    } catch (err) {
      alert('İşlem başarısız');
    } finally {
      setActionLoading(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm('Bu kullanıcı kalıcı olarak silinecek. Emin misiniz?')) return;
    
    setActionLoading(true);
    try {
      await axios.delete(`/api/admin/users/${id}`);
      navigate('/users');
    } catch (err) {
      alert('Kullanıcı silinemedi');
    } finally {
      setActionLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-muted-foreground">Yükleniyor...</div>
      </div>
    );
  }

  if (!user) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-4">
        <p className="text-muted-foreground">Kullanıcı bulunamadı</p>
        <Button onClick={() => navigate('/users')}>Geri Dön</Button>
      </div>
    );
  }

  const userData = user.user;
  const userSkins = user.skins || [];

  const wins = games.filter(g => g.winner_id === parseInt(id)).length;
  const totalGold = games.reduce((sum, g) => {
    const gold = g.player1_id === parseInt(id) ? g.gold_earned_p1 : g.gold_earned_p2;
    return sum + (gold || 0);
  }, 0);

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-4">
        <Button variant="ghost" size="icon" onClick={() => navigate('/users')}>
          <ArrowLeft className="h-5 w-5" />
        </Button>
        <div>
          <h1 className="text-3xl font-bold">{userData.username}</h1>
          <p className="text-muted-foreground">Kullanıcı detayları</p>
        </div>
      </div>

      <div className="grid gap-6 md:grid-cols-3">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Toplam Altın</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-3xl font-bold text-yellow-500">{userData.gold}</div>
            <p className="text-xs text-muted-foreground mt-1">Oyunlardan: +{totalGold}</p>
          </CardContent>
        </Card>
        
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Toplam Oyun</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-3xl font-bold text-primary">{games.length}</div>
            <p className="text-xs text-muted-foreground mt-1">{wins} galibiyet</p>
          </CardContent>
        </Card>
        
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Skin Sayısı</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-3xl font-bold text-blue-500">{userSkins.length}</div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Kullanıcı Bilgileri</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 md:grid-cols-2">
            <div className="space-y-3">
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">ID</span>
                <span className="font-mono">{userData.id}</span>
              </div>
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">Kullanıcı Adı</span>
                <span>{userData.username}</span>
              </div>
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">E-posta</span>
                <span>{userData.email || '-'}</span>
              </div>
            </div>
            <div className="space-y-3">
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">Hesap Tipi</span>
                {userData.is_guest ? (
                  <Badge variant="secondary">Misafir</Badge>
                ) : (
                  <Badge variant="success">Kayıtlı</Badge>
                )}
              </div>
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">Durum</span>
                {userData.is_banned ? (
                  <Badge variant="destructive">Yasaklı</Badge>
                ) : (
                  <Badge variant="success">Aktif</Badge>
                )}
              </div>
              <div className="flex justify-between py-2 border-b">
                <span className="text-muted-foreground">Kayıt Tarihi</span>
                <span>{new Date(userData.created_at).toLocaleString('tr-TR')}</span>
              </div>
            </div>
          </div>
          
          <div className="flex flex-wrap gap-2 mt-6">
            <Button onClick={() => setGoldDialog({ open: true, amount: '' })}>
              <Coins className="h-4 w-4 mr-2" />
              Altın Ekle
            </Button>
            <Button
              variant={userData.is_banned ? 'default' : 'destructive'}
              onClick={handleBan}
              disabled={actionLoading}
            >
              <Ban className="h-4 w-4 mr-2" />
              {userData.is_banned ? 'Yasağı Kaldır' : 'Yasakla'}
            </Button>
            <Button variant="destructive" onClick={handleDelete} disabled={actionLoading}>
              <Trash2 className="h-4 w-4 mr-2" />
              Sil
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Oyun Geçmişi ({games.length})</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {games.length === 0 ? (
            <p className="text-center py-8 text-muted-foreground">Henüz oyun oynamamış</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Oyun ID</TableHead>
                  <TableHead>Tarih</TableHead>
                  <TableHead>Süre</TableHead>
                  <TableHead>Skor</TableHead>
                  <TableHead>Altın</TableHead>
                  <TableHead>Sonuç</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {games.map((game) => {
                  const isPlayer1 = game.player1_id === parseInt(id);
                  const score = isPlayer1 ? game.player1_score : game.player2_score;
                  const gold = isPlayer1 ? game.gold_earned_p1 : game.gold_earned_p2;
                  const isWinner = game.winner_id === parseInt(id);
                  
                  return (
                    <TableRow key={game.id}>
                      <TableCell className="font-mono text-xs">
                        {game.id.substring(0, 8)}...
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <Calendar className="h-4 w-4 text-muted-foreground" />
                          {new Date(game.played_at).toLocaleDateString('tr-TR')}
                        </div>
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <Clock className="h-4 w-4 text-muted-foreground" />
                          {game.duration_seconds || 0} sn
                        </div>
                      </TableCell>
                      <TableCell className="font-medium">{score}</TableCell>
                      <TableCell className="text-yellow-500">+{gold || 0}</TableCell>
                      <TableCell>
                        {isWinner ? (
                          <Badge variant="success">
                            <Trophy className="h-3 w-3 mr-1" />
                            Kazandı
                          </Badge>
                        ) : (
                          <Badge variant="destructive">Kaybetti</Badge>
                        )}
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {/* Gold Dialog */}
      <Dialog open={goldDialog.open} onOpenChange={(open) => setGoldDialog({ ...goldDialog, open })}>
        <DialogContent onClose={() => setGoldDialog({ open: false, amount: '' })}>
          <DialogHeader>
            <DialogTitle>Altın Ekle</DialogTitle>
            <DialogDescription>
              {userData.username} kullanıcısına altın ekle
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
            <Button variant="outline" onClick={() => setGoldDialog({ open: false, amount: '' })}>
              İptal
            </Button>
            <Button onClick={handleAddGold} disabled={actionLoading}>
              {actionLoading ? 'Ekleniyor...' : 'Ekle'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default UserDetail;

<?php
// Voozira Remote relay - consent-based only. No unattended access.
// Sessions live in remote_data/ next to this file. Manual disconnect deletes session.
header('Access-Control-Allow-Origin: *');
header('Access-Control-Allow-Headers: Content-Type, X-Token');
header('Access-Control-Allow-Methods: GET, POST, OPTIONS');
if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') { exit; }
$dir = __DIR__ . '/remote_data';
if (!is_dir($dir)) { @mkdir($dir, 0755, true); }
function out($a, $code = 200) { http_response_code($code); header('Content-Type: application/json'); echo json_encode($a); exit; }
function body() { $r = file_get_contents('php://input'); $j = json_decode($r, true); return is_array($j) ? $j : []; }
function sessFile($code) { global $dir; return $dir . '/s_' . preg_replace('/[^0-9]/', '', $code) . '.json'; }
function loadS($code) { $f = sessFile($code); if (!file_exists($f)) return null; $s = json_decode(file_get_contents($f), true); return is_array($s) ? $s : null; }
function saveS($s) { file_put_contents(sessFile($s['code']), json_encode($s), LOCK_EX); }
function tok() { return bin2hex(random_bytes(24)); }
$action = $_GET['action'] ?? '';
$b = ($action === 'frame_upload') ? [] : body();
$code = preg_replace('/[^0-9]/', '', (string)($b['code'] ?? ($_GET['code'] ?? '')));
$token = (string)($b['token'] ?? ($_SERVER['HTTP_X_TOKEN'] ?? ''));

if ($action === 'host_register') {
    for ($i = 0; $i < 20; $i++) {
        $code = (string)random_int(100000000, 999999999);
        if (!file_exists(sessFile($code))) break;
    }
    $s = ['code'=>$code,'host_token'=>tok(),'viewer_token'=>'','status'=>'waiting_viewer',
          'created'=>time(),'host_seen'=>time(),'viewer_seen'=>0,'frame_seq'=>0,'inputs'=>[]];
    saveS($s);
    out(['ok'=>true,'code'=>$code,'host_token'=>$s['host_token']]);
}
// Serialize all read-modify-write on a session: frame_upload, status and
// input_send run concurrently and previously overwrote each other's saves
// (status reverted connected -> pending_accept, viewer stuck Connecting).
$lockFh = null;
if ($code) { $lockFh = fopen($dir . '/l_' . $code . '.lock', 'c'); if ($lockFh) flock($lockFh, LOCK_EX); }
$s = $code ? loadS($code) : null;
if (!$s) out(['ok'=>false,'error'=>'code not found'], 404);
$isHost = $token !== '' && hash_equals($s['host_token'], $token);
$isViewer = $token !== '' && $s['viewer_token'] !== '' && hash_equals($s['viewer_token'], $token);

switch ($action) {
case 'viewer_join':
    if ($s['status'] === 'connected' || $s['status'] === 'pending_accept') out(['ok'=>false,'error'=>'busy'], 409);
    $s['viewer_token'] = tok(); $s['status'] = 'pending_accept'; $s['viewer_seen'] = time();
    saveS($s); out(['ok'=>true,'viewer_token'=>$s['viewer_token'],'status'=>$s['status']]);
case 'host_poll':
    if (!$isHost) out(['ok'=>false,'error'=>'auth'], 401);
    $s['host_seen'] = time(); saveS($s);
    out(['ok'=>true,'status'=>$s['status']]);
case 'host_accept':
    if (!$isHost) out(['ok'=>false,'error'=>'auth'], 401);
    if ($s['status'] !== 'pending_accept') out(['ok'=>false,'error'=>'no pending viewer'], 409);
    $s['status'] = 'connected'; saveS($s); out(['ok'=>true,'status'=>'connected']);
case 'host_reject':
    if (!$isHost) out(['ok'=>false,'error'=>'auth'], 401);
    $s['status'] = 'waiting_viewer'; $s['viewer_token'] = ''; saveS($s); out(['ok'=>true]);
case 'status':
    if (!$isHost && !$isViewer) out(['ok'=>false,'error'=>'auth'], 401);
    if ($isHost) $s['host_seen'] = time(); else $s['viewer_seen'] = time();
    saveS($s);
    out(['ok'=>true,'status'=>$s['status'],'frame_seq'=>$s['frame_seq'],
         'host_age'=>time()-$s['host_seen'],'viewer_age'=>$s['viewer_seen']?time()-$s['viewer_seen']:-1]);
case 'frame_upload':
    if (!$isHost || $s['status'] !== 'connected') out(['ok'=>false,'error'=>'not connected'], 403);
    $data = file_get_contents('php://input');
    if (strlen($data) < 100 || strlen($data) > 3000000) out(['ok'=>false,'error'=>'bad frame'], 400);
    global $dir;
    file_put_contents($dir . '/f_' . $code . '.jpg', $data, LOCK_EX);
    $s['frame_seq']++; $s['host_seen'] = time();
    // drain inputs in same response
    $inputs = $s['inputs']; $s['inputs'] = []; saveS($s);
    out(['ok'=>true,'seq'=>$s['frame_seq'],'inputs'=>$inputs]);
case 'frame_get':
    if (!$isViewer || $s['status'] !== 'connected') out(['ok'=>false,'error'=>'not connected'], 403);
    global $dir; $f = $dir . '/f_' . $code . '.jpg';
    if (!file_exists($f)) out(['ok'=>false,'error'=>'no frame yet'], 404);
    $s['viewer_seen'] = time(); saveS($s);
    header('Content-Type: image/jpeg'); header('Cache-Control: no-store');
    header('X-Frame-Seq: ' . $s['frame_seq']);
    readfile($f); exit;
case 'input_send':
    if (!$isViewer || $s['status'] !== 'connected') out(['ok'=>false,'error'=>'not connected'], 403);
    $ev = $b['event'] ?? null;
    if (!is_array($ev)) out(['ok'=>false,'error'=>'bad event'], 400);
    if (count($s['inputs']) < 200) $s['inputs'][] = $ev;
    $s['viewer_seen'] = time(); saveS($s); out(['ok'=>true]);
case 'disconnect':
    if (!$isHost && !$isViewer) out(['ok'=>false,'error'=>'auth'], 401);
    global $dir;
    if ($isViewer && !$isHost) {
        // Viewer leaves: host ID stays alive for the next connection.
        $s['status'] = 'waiting_viewer'; $s['viewer_token'] = ''; $s['viewer_seen'] = 0;
        @unlink($dir . '/f_' . $code . '.jpg');
        saveS($s);
        out(['ok'=>true,'status'=>'disconnected']);
    }
    @unlink(sessFile($code)); @unlink($dir . '/f_' . $code . '.jpg');
    out(['ok'=>true,'status'=>'disconnected']);
default:
    out(['ok'=>false,'error'=>'unknown action'], 404);
}

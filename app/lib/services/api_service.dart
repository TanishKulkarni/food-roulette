import 'dart:convert';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

// Android emulator reaches your PC at 10.0.2.2.
// On a real phone use your PC's Wi-Fi IP, e.g. http://192.168.1.5:8080
const baseUrl = 'https://food-roulette-1.onrender.com';

class ApiException implements Exception {
  final String message;
  ApiException(this.message);
  @override
  String toString() => message;
}

class ApiService {
  ApiService._();
  static final instance = ApiService._();
  final _storage = const FlutterSecureStorage();
  String? _token;

  Future<bool> loadToken() async {
    _token = await _storage.read(key: 'token');
    return _token != null;
  }

  Future<void> logout() async {
    _token = null;
    await _storage.delete(key: 'token');
  }

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    if (_token != null) 'Authorization': 'Bearer $_token',
  };

  dynamic _handle(http.Response r) {
    final body = r.body.isEmpty ? null : jsonDecode(r.body);
    if (r.statusCode >= 400) {
      throw ApiException(
        body is Map && body['error'] != null
            ? body['error']
            : 'Error ${r.statusCode}',
      );
    }
    return body;
  }

  Future<dynamic> get(String path) async =>
      _handle(await http.get(Uri.parse('$baseUrl$path'), headers: _headers));

  Future<dynamic> post(String path, Map<String, dynamic> data) async => _handle(
    await http.post(
      Uri.parse('$baseUrl$path'),
      headers: _headers,
      body: jsonEncode(data),
    ),
  );

  Future<void> _saveToken(Map res) async {
    _token = res['token'];
    await _storage.write(key: 'token', value: _token);
  }

  Future<void> login(String email, String password) async => _saveToken(
    await post('/auth/login', {'email': email, 'password': password}),
  );

  Future<void> register(String name, String email, String password) async =>
      _saveToken(
        await post('/auth/register', {
          'name': name,
          'email': email,
          'password': password,
        }),
      );

  Map<String, String> get _authHeaders => {
    'Content-Type': 'application/json',
    if (_token != null) 'Authorization': 'Bearer $_token',
  };

  dynamic _decode(http.Response res) {
    final body = res.body.isEmpty ? null : jsonDecode(res.body);
    if (res.statusCode >= 400) {
      throw ApiException(
        body is Map && body['error'] != null
            ? body['error'].toString()
            : 'Request failed (${res.statusCode})',
      );
    }
    return body;
  }

  Future<List<dynamic>> getGroups() async {
    final res = await http.get(
      Uri.parse('$baseUrl/api/groups'),
      headers: _authHeaders,
    );
    final data = _decode(res);
    return data is List ? data : (data['groups'] ?? []);
  }

  Future<Map<String, dynamic>> createGroup(String name) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/groups'),
      headers: _authHeaders,
      body: jsonEncode({'name': name}),
    );
    return _decode(res);
  }

  Future<void> joinGroup(String code) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/groups/join'),
      headers: _authHeaders,
      body: jsonEncode({'invite_code': code.trim().toUpperCase()}),
    );
    _decode(res);
  }

  Future<List<dynamic>> getMembers(String groupId) async {
    final res = await http.get(
      Uri.parse('$baseUrl/api/groups/$groupId/members'),
      headers: _authHeaders,
    );
    final data = _decode(res);
    return data is List ? data : (data['members'] ?? []);
  }

  Future<Map<String, dynamic>> startSession(
    String groupId,
    String restaurant,
    int seconds,
    List<String> items, [
    List<String> reasons = const [],
  ]) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/groups/$groupId/sessions'),
      headers: _authHeaders,
      body: jsonEncode({
        'restaurant': restaurant,
        'duration_seconds': seconds,
        'items': items,
        'reasons': reasons,
      }),
    );
    return _decode(res);
  }

  Future<Map<String, dynamic>?> latestSession(String groupId) async {
    final res = await http.get(
      Uri.parse('$baseUrl/api/groups/$groupId/sessions/latest'),
      headers: _authHeaders,
    );
    return _decode(res)['session'];
  }

  Future<Map<String, dynamic>> getSession(String id) async {
    final res = await http.get(
      Uri.parse('$baseUrl/api/sessions/$id'),
      headers: _authHeaders,
    );
    return _decode(res);
  }

  Future<void> vote(String sessionId, String itemId) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/sessions/$sessionId/vote'),
      headers: _authHeaders,
      body: jsonEncode({'item_id': itemId}),
    );
    _decode(res);
  }

  Future<Map<String, dynamic>> getResults(String id) async {
    final res = await http.get(
      Uri.parse('$baseUrl/api/sessions/$id/results'),
      headers: _authHeaders,
    );
    return _decode(res);
  }

  Future<List<dynamic>> suggestDishes(
    String restaurant,
    String preferences,
  ) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/suggest'),
      headers: _authHeaders,
      body: jsonEncode({'restaurant': restaurant, 'preferences': preferences}),
    );
    return _decode(res)['dishes'] ?? [];
  }

  Future<void> registerDevice(String token) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/devices'),
      headers: _authHeaders,
      body: jsonEncode({'token': token}),
    );
    _decode(res);
  }
}

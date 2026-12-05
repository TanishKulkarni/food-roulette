import 'dart:async';
import 'package:flutter/material.dart';
import '../services/api_service.dart';

class VotingScreen extends StatefulWidget {
  final String sessionId;
  const VotingScreen({super.key, required this.sessionId});
  @override
  State<VotingScreen> createState() => _VotingScreenState();
}

class _VotingScreenState extends State<VotingScreen> {
  final api = ApiService.instance;
  Map<String, dynamic>? session;
  Map<String, dynamic>? results;
  int secondsLeft = 0;
  int _ticks = 0;
  Timer? _tick;
  String? error;

  @override
  void initState() {
    super.initState();
    _load();
    _tick = Timer.periodic(const Duration(seconds: 1), (_) {
      if (secondsLeft > 0) {
        setState(() => secondsLeft--);
        _ticks++;
        // refresh every 3s for the live counter, and fetch results when time's up
        if (secondsLeft == 0 || _ticks % 3 == 0) _load();
      }
    });
  }

  @override
  void dispose() {
    _tick?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final s = await api.getSession(widget.sessionId);
      Map<String, dynamic>? r;
      if (s['closed'] == true) r = await api.getResults(widget.sessionId);
      if (!mounted) return;
      setState(() {
        session = s;
        secondsLeft = s['seconds_left'] ?? 0;
        results = r;
        error = null;
      });
    } catch (e) {
      if (mounted) setState(() => error = e.toString());
    }
  }

  Future<void> _vote(String itemId) async {
    try {
      await api.vote(widget.sessionId, itemId);
      await _load();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.toString())));
      }
    }
  }

  String get _clock =>
      '${(secondsLeft ~/ 60).toString().padLeft(2, '0')}:${(secondsLeft % 60).toString().padLeft(2, '0')}';

  @override
  Widget build(BuildContext context) {
    final s = session;
    final res = results;
    if (error != null) {
      return Scaffold(
        appBar: AppBar(),
        body: Center(child: Text(error ?? '')),
      );
    }
    if (s == null) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }

    final items = s['items'] as List;
    final myVote = s['my_vote'];
    final closed = s['closed'] == true;
    final winner = res?['winner'];

    return Scaffold(
      appBar: AppBar(title: Text(closed ? 'Results' : 'Vote now!')),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (!closed) ...[
              Text(
                _clock,
                textAlign: TextAlign.center,
                style: const TextStyle(
                  fontSize: 56,
                  fontWeight: FontWeight.bold,
                ),
              ),
              const Text(
                'Results stay hidden until time is up',
                textAlign: TextAlign.center,
              ),
              if (s['member_count'] != null)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text(
                    '🗳️ ${s['voted_count']} of ${s['member_count']} voted',
                    textAlign: TextAlign.center,
                    style: const TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              const SizedBox(height: 16),
              for (final it in items)
                Card(
                  color: myVote == it['id'] ? Colors.green.shade100 : null,
                  child: ListTile(
                    title: Text(it['name']),
                    subtitle: (it['reason'] ?? '').toString().isEmpty
                        ? null
                        : Text(it['reason']),
                    trailing: myVote == it['id']
                        ? const Icon(Icons.check_circle, color: Colors.green)
                        : const Icon(Icons.radio_button_unchecked),
                    onTap: () => _vote(it['id']),
                  ),
                ),
            ] else if (res != null) ...[
              if (winner != null)
                Card(
                  color: Colors.amber.shade100,
                  child: ListTile(
                    leading: const Text('🏆', style: TextStyle(fontSize: 32)),
                    title: Text(
                      winner['name'],
                      style: const TextStyle(
                        fontSize: 22,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    subtitle: Text('${winner['votes']} votes'),
                  ),
                )
              else
                const Text('Nobody voted 😅', textAlign: TextAlign.center),
              const SizedBox(height: 16),
              for (final r in res['results'] as List)
                ListTile(
                  title: Text(r['name']),
                  trailing: Text('${r['votes']} votes'),
                ),
            ],
          ],
        ),
      ),
    );
  }
}

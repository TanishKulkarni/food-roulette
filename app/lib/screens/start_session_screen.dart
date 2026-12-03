import 'package:flutter/material.dart';
import '../services/api_service.dart';
import 'voting_screen.dart';

class StartSessionScreen extends StatefulWidget {
  final String groupId;
  const StartSessionScreen({super.key, required this.groupId});
  @override
  State<StartSessionScreen> createState() => _StartSessionScreenState();
}

class _StartSessionScreenState extends State<StartSessionScreen> {
  final _restaurant = TextEditingController();
  final _items = List.generate(5, (_) => TextEditingController());
  int _minutes = 2;
  bool _loading = false;
  String? _error;

  Future<void> _start() async {
    final items = _items
        .map((c) => c.text.trim())
        .where((s) => s.isNotEmpty)
        .toList();
    if (_restaurant.text.trim().isEmpty || items.length < 2) {
      setState(() => _error = 'Enter a restaurant and at least 2 dishes');
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final s = await ApiService.instance.startSession(
        widget.groupId,
        _restaurant.text.trim(),
        _minutes * 60,
        items,
      );
      if (!mounted) return;
      Navigator.pushReplacement(
        context,
        MaterialPageRoute(builder: (_) => VotingScreen(sessionId: s['id'])),
      );
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Start a vote')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          TextField(
            controller: _restaurant,
            decoration: const InputDecoration(labelText: 'Restaurant'),
          ),
          const SizedBox(height: 16),
          const Text('Dishes (2 to 5)'),
          for (var i = 0; i < 5; i++)
            TextField(
              controller: _items[i],
              decoration: InputDecoration(labelText: 'Dish ${i + 1}'),
            ),
          const SizedBox(height: 16),
          Row(
            children: [
              const Text('Timer: '),
              DropdownButton<int>(
                value: _minutes,
                items: [1, 2, 5, 10]
                    .map(
                      (m) => DropdownMenuItem(value: m, child: Text('$m min')),
                    )
                    .toList(),
                onChanged: (v) => setState(() => _minutes = v ?? 2),
              ),
            ],
          ),
          if (_error != null)
            Text(_error ?? '', style: const TextStyle(color: Colors.red)),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: _loading ? null : _start,
            child: Text(_loading ? 'Starting...' : 'Start voting'),
          ),
        ],
      ),
    );
  }
}

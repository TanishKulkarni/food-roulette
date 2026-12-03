import 'package:flutter/material.dart';
import '../services/api_service.dart';
import 'group_detail_screen.dart';

class GroupsScreen extends StatefulWidget {
  const GroupsScreen({super.key});
  @override
  State<GroupsScreen> createState() => _GroupsScreenState();
}

class _GroupsScreenState extends State<GroupsScreen> {
  final api = ApiService.instance;
  List<dynamic> groups = [];
  bool loading = true;
  String? error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      loading = true;
      error = null;
    });
    try {
      groups = await api.getGroups();
    } catch (e) {
      error = e.toString();
    }
    if (mounted) setState(() => loading = false);
  }

  Future<void> _askAndRun(
    String title,
    String hint,
    Future<void> Function(String) action,
  ) async {
    final ctrl = TextEditingController();
    final value = await showDialog<String>(
      context: context,
      builder: (_) => AlertDialog(
        title: Text(title),
        content: TextField(
          controller: ctrl,
          decoration: InputDecoration(hintText: hint),
          autofocus: true,
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, ctrl.text),
            child: const Text('OK'),
          ),
        ],
      ),
    );
    if (value == null || value.trim().isEmpty) return;
    try {
      await action(value.trim());
      await _load();
    } catch (e) {
      if (mounted)
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(e.toString())));
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('My Groups'),
        actions: [
          IconButton(
            icon: const Icon(Icons.group_add),
            tooltip: 'Join with code',
            onPressed: () =>
                _askAndRun('Join a group', 'Invite code', api.joinGroup),
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton.extended(
        icon: const Icon(Icons.add),
        label: const Text('New group'),
        onPressed: () => _askAndRun(
          'Create a group',
          'Group name',
          (n) => api.createGroup(n),
        ),
      ),
      body: loading
          ? const Center(child: CircularProgressIndicator())
          : error != null
          ? Center(child: Text(error!))
          : groups.isEmpty
          ? const Center(child: Text('No groups yet. Create or join one!'))
          : RefreshIndicator(
              onRefresh: _load,
              child: ListView.builder(
                itemCount: groups.length,
                itemBuilder: (_, i) {
                  final g = groups[i];
                  return ListTile(
                    leading: const Icon(Icons.restaurant),
                    title: Text(g['name'] ?? ''),
                    subtitle: Text('Code: ${g['invite_code'] ?? '-'}'),
                    trailing: const Icon(Icons.chevron_right),
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(
                        builder: (_) => GroupDetailScreen(group: g),
                      ),
                    ),
                  );
                },
              ),
            ),
    );
  }
}

// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.newMux
// address: 0x719140
// body: available
// range: 0x719140-0x719324 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00719218) */
/* WARNING: Removing unreachable block (ram,0x00719297) */
/* Golang function info: {@address 00a64158 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:155
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.newMux(struct? {8, 8}, 8) ??? */

pxcloud_next_internal_tunnel_muxPC *
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_newMux
          (context_Context_itab *param_1,unsafe_Pointer param_2,
          pxcloud_next_internal_tunnel_Stats *param_3)

{
  runtime_hchan *prVar1;
  runtime_hchan *prVar2;
  uint8 *puVar3;
  runtime_hchan *prVar4;
  pxcloud_next_internal_tunnel_muxPC *ppVar5;
  net_UDPAddr *pnVar6;
  context_Context parent;
  multireturn_context_Context_context_CancelFunc___ mVar7;
  __uint8 _Var8;
  undefined1 uStack0000000000000000;
  context_Context_itab *pcStack0000000000000008;
  unsafe_Pointer pvStack0000000000000010;
  pxcloud_next_internal_tunnel_Stats *ppStack0000000000000018;
  
  pcStack0000000000000008 = param_1;
  ppStack0000000000000018 = param_3;
  pvStack0000000000000010 = param_2;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  parent.data = pvStack0000000000000010;
  parent.tab = pcStack0000000000000008;
  mVar7 = context::context_WithCancel(parent);
  prVar1 = runtime::runtime_makechan(&chan___uint8___Chan_type,0x100);
  prVar2 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x200);
  _Var8 = runtime::runtime_makeslicecopy
                    (&uint8___Uint8_type,0x10,slice_12__00b27f50.len,slice_12__00b27f50.array);
  puVar3 = _Var8.array;
  puVar3[0xc] = 0x7f;
  puVar3[0xd] = 0;
  puVar3[0xe] = 0;
  puVar3[0xf] = 1;
  prVar4 = runtime::runtime_makechan(&chan_struct______Chan_type,0);
  ppVar5 = runtime::runtime_newobject(&pxcloud_next_internal_tunnel_muxPC___Struct_type.Type);
  (ppVar5->ctx).tab = mVar7.~r0.tab;
  (ppVar5->ctx).data = mVar7.~r0.data;
  ppVar5->cancel = mVar7.~r1;
  ppVar5->incoming = prVar1;
  ppVar5->wire = prVar2;
  pnVar6 = runtime::runtime_newobject(&net::net_UDPAddr___Struct_type.Type);
  (pnVar6->IP).len = 0x10;
  (pnVar6->IP).cap = 0x10;
  (pnVar6->IP).array = puVar3;
  pnVar6->Port = 1;
  ppVar5->addr = pnVar6;
  ppVar5->stats = ppStack0000000000000018;
  ppVar5->changed = prVar4;
  return ppVar5;
}


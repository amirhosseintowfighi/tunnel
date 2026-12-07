// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*Stats).bindQueue
// address: 0x71f340
// body: available
// range: 0x71f340-0x71f417 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0071f3ac) */
/* Golang function info: {@address 00a64fd8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/telemetry.go:137
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*Stats).bindQueue(8, 8, 8, 8) ???
   Golang signature [params_missing, return_info_missing]: func (*Stats) bindQueue(???) ???
   Golang method in type {@address 008006c0 *tunnel.Stats} */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___Stats__bindQueue
               (pxcloud_next_internal_tunnel_Stats *self)

{
  int iVar1;
  sync_RWMutex *self_00;
  pxcloud_next_internal_tunnel_Stats *extraout_RAX;
  undefined8 in_RCX;
  int iVar2;
  undefined8 extraout_RCX;
  undefined8 in_RBX;
  undefined8 extraout_RBX;
  undefined1 *unaff_RBP;
  undefined1 *puVar3;
  undefined8 in_RDI;
  undefined8 extraout_RDI;
  pxcloud_next_internal_tunnel_Stats *self_spill;
  
  do {
    puVar3 = unaff_RBP;
    if (CURRENT_G.stackguard0 < register0x00000020) {
      puVar3 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + 8) = self;
      *(undefined8 *)((int)register0x00000020 + 0x10) = in_RBX;
      *(undefined8 *)((int)register0x00000020 + 0x18) = in_RCX;
      *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
      self_00 = &(self->diag).queueMu;
      *(sync_RWMutex **)((int)register0x00000020 + -0x10) = self_00;
      *(undefined8 *)((int)register0x00000020 + -0x20) = 0x71f378;
      sync::sync___RWMutex__Lock(self_00);
      if (*(uint *)((int)register0x00000020 + 0x10) < 0xb) {
        iVar2 = *(uint *)((int)register0x00000020 + 0x10) * 0x10;
        iVar1 = *(int *)((int)register0x00000020 + 8);
        *(undefined8 *)(iVar1 + 0x118 + iVar2) = *(undefined8 *)((int)register0x00000020 + 0x20);
        *(undefined8 *)(iVar1 + 0x110 + iVar2) = *(undefined8 *)((int)register0x00000020 + 0x18);
        *(undefined8 *)((int)register0x00000020 + -0x20) = 0x71f3d7;
        sync::sync___RWMutex__Unlock(*(sync_RWMutex **)((int)register0x00000020 + -0x10));
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x20) = 0x71f3e5;
      runtime::runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x18);
      self = extraout_RAX;
      in_RCX = extraout_RCX;
      in_RBX = extraout_RBX;
      in_RDI = extraout_RDI;
    }
    *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + 8) = self;
    *(undefined8 *)((int)register0x00000020 + 0x10) = in_RBX;
    *(undefined8 *)((int)register0x00000020 + 0x18) = in_RCX;
    *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x71f3ff;
    runtime::runtime_morestack_noctxt();
    self = *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + 8);
    in_RBX = *(undefined8 *)((int)register0x00000020 + 0x10);
    in_RCX = *(undefined8 *)((int)register0x00000020 + 0x18);
    in_RDI = *(undefined8 *)((int)register0x00000020 + 0x20);
    unaff_RBP = puVar3;
  } while( true );
}


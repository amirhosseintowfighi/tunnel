// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.enqueue
// address: 0x719c40
// body: available
// range: 0x719c40-0x719dd7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64470 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:233
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.enqueue(8) ??? */

int * pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_enqueue
                (runtime_hchan *param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
                undefined8 param_5,undefined8 param_6,undefined8 param_7,undefined8 param_8,
                undefined1 param_9)

{
  int *piVar1;
  uint uVar2;
  int iVar3;
  bool bVar4;
  int *piVar5;
  int *piVar6;
  runtime_hchan *extraout_RAX;
  uint *extraout_RCX;
  uint *puVar7;
  undefined8 extraout_RCX_00;
  int *extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined1 *unaff_RBP;
  undefined1 *puVar8;
  undefined8 extraout_RSI;
  undefined8 extraout_RDI;
  undefined8 extraout_R8;
  undefined8 extraout_R9;
  undefined8 extraout_R10;
  undefined1 extraout_R11B;
  bool bVar9;
  
  do {
    puVar8 = unaff_RBP;
    if (CURRENT_G.stackguard0 < register0x00000020) {
      puVar8 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(runtime_hchan **)((int)register0x00000020 + 0x18) = param_1;
      *(undefined8 *)((int)register0x00000020 + 0x20) = param_2;
      *(undefined8 *)((int)register0x00000020 + 0x28) = param_3;
      *(undefined8 *)((int)register0x00000020 + 0x30) = param_4;
      *(undefined8 *)((int)register0x00000020 + 0x38) = param_5;
      *(undefined8 *)((int)register0x00000020 + 0x40) = param_6;
      *(undefined8 *)((int)register0x00000020 + 0x48) = param_7;
      *(undefined8 *)((int)register0x00000020 + 0x50) = param_8;
      *(undefined1 *)((int)register0x00000020 + 0x58) = param_9;
      *(undefined8 *)((int)register0x00000020 + -0x48) =
           *(undefined8 *)((int)register0x00000020 + 0x20);
      *(undefined8 *)((int)register0x00000020 + -0x40) =
           *(undefined8 *)((int)register0x00000020 + 0x28);
      *(undefined8 *)((int)register0x00000020 + -0x38) =
           *(undefined8 *)((int)register0x00000020 + 0x30);
      *(undefined8 *)((int)register0x00000020 + -0x30) =
           *(undefined8 *)((int)register0x00000020 + 0x38);
      *(undefined8 *)((int)register0x00000020 + -0x28) =
           *(undefined8 *)((int)register0x00000020 + 0x40);
      *(undefined8 *)((int)register0x00000020 + -0x20) =
           *(undefined8 *)((int)register0x00000020 + 0x48);
      *(undefined8 *)((int)register0x00000020 + -0x18) =
           *(undefined8 *)((int)register0x00000020 + 0x50);
      *(undefined8 *)((int)register0x00000020 + -0x10) =
           *(undefined8 *)((int)register0x00000020 + 0x58);
      *(undefined8 *)((int)register0x00000020 + -0x60) = 0x719cc9;
      bVar4 = runtime::runtime_selectnbsend(param_1,(undefined8 *)((int)register0x00000020 + -0x48))
      ;
      if (!bVar4) {
        if (*(uint *)((int)register0x00000020 + 0x10) < 0xb) {
          uVar2 = *(uint *)(&DAT_00ae84c0 + *(uint *)((int)register0x00000020 + 0x10) * 8);
          iVar3 = *(int *)((int)register0x00000020 + 8);
          LOCK();
          piVar5 = (int *)(iVar3 + 0x2d0);
          *piVar5 = *piVar5 + 1;
          UNLOCK();
          if (uVar2 < 0x14) {
            piVar5 = (int *)(iVar3 + uVar2 * 8);
            LOCK();
            *piVar5 = *piVar5 + 1;
            UNLOCK();
            return piVar5;
          }
          *(undefined8 *)((int)register0x00000020 + -0x60) = 0x719d46;
          runtime::runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x60) = 0x719d4b;
        runtime::runtime_panicBounds();
        puVar7 = extraout_RCX;
        piVar5 = extraout_RBX;
        goto LAB_00719d4b;
      }
      *(undefined8 *)((int)register0x00000020 + -0x60) = 0x719cd7;
      piVar5 = (int *)runtime::runtime_chanlen(*(runtime_hchan **)((int)register0x00000020 + 0x18));
      if (*(uint *)((int)register0x00000020 + 0x10) < 0xb) {
        puVar7 = (uint *)(*(int *)((int)register0x00000020 + 8) +
                          *(uint *)((int)register0x00000020 + 0x10) * 8 + 0xa0);
        piVar6 = (int *)*puVar7;
        while( true ) {
          if (piVar5 <= piVar6) {
            return piVar5;
          }
          LOCK();
          piVar1 = (int *)*puVar7;
          bVar9 = piVar6 == piVar1;
          if (bVar9) {
            *puVar7 = (uint)piVar5;
          }
          else {
            piVar6 = piVar1;
          }
          UNLOCK();
          if (bVar9) break;
LAB_00719d4b:
          piVar6 = (int *)*puVar7;
        }
        return piVar6;
      }
      *(undefined8 *)((int)register0x00000020 + -0x60) = 0x719d6f;
      runtime::runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x58);
      param_1 = extraout_RAX;
      param_3 = extraout_RCX_00;
      param_2 = extraout_RBX_00;
      param_5 = extraout_RSI;
      param_4 = extraout_RDI;
      param_6 = extraout_R8;
      param_7 = extraout_R9;
      param_8 = extraout_R10;
      param_9 = extraout_R11B;
    }
    *(runtime_hchan **)((int)register0x00000020 + 0x18) = param_1;
    *(undefined8 *)((int)register0x00000020 + 0x20) = param_2;
    *(undefined8 *)((int)register0x00000020 + 0x28) = param_3;
    *(undefined8 *)((int)register0x00000020 + 0x30) = param_4;
    *(undefined8 *)((int)register0x00000020 + 0x38) = param_5;
    *(undefined8 *)((int)register0x00000020 + 0x40) = param_6;
    *(undefined8 *)((int)register0x00000020 + 0x48) = param_7;
    *(undefined8 *)((int)register0x00000020 + 0x50) = param_8;
    *(undefined1 *)((int)register0x00000020 + 0x58) = param_9;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x719da5;
    runtime::runtime_morestack_noctxt();
    param_1 = *(runtime_hchan **)((int)register0x00000020 + 0x18);
    param_2 = *(undefined8 *)((int)register0x00000020 + 0x20);
    param_3 = *(undefined8 *)((int)register0x00000020 + 0x28);
    param_4 = *(undefined8 *)((int)register0x00000020 + 0x30);
    param_5 = *(undefined8 *)((int)register0x00000020 + 0x38);
    param_6 = *(undefined8 *)((int)register0x00000020 + 0x40);
    param_7 = *(undefined8 *)((int)register0x00000020 + 0x48);
    param_8 = *(undefined8 *)((int)register0x00000020 + 0x50);
    param_9 = *(undefined1 *)((int)register0x00000020 + 0x58);
    unaff_RBP = puVar8;
  } while( true );
}

